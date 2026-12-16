// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"strings"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
)

const localIssuer = "queerqueergo:local"

type LocalRegistration struct {
	Session
	Codes []string `json:"codes"`
}

func (s *Service) limitLocal(ctx context.Context, operation, client, subject string) error {
	if s.localKey == "" {
		return ErrAccess
	}
	network, err := clientNetwork(client)
	if err != nil {
		return ErrLogin
	}
	clientLimit := 30
	if operation == "register" || operation == "recover" {
		clientLimit = 8
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM publication_local_attempts WHERE window_start < now()-interval '10 minutes'`); err != nil {
			return err
		}
		limits := []struct {
			key   string
			count int
		}{
			{"global", 240}, {operation + "\x00net\x00" + network, clientLimit}, {operation + "\x00subject\x00" + subject, 10},
		}
		if operation == "staff-password" {
			limits[0].key = "staff-password-global"
		}
		if operation == "oidc-start" {
			limits[0].key = "oidc-global"
			limits = limits[:2]
		}
		for _, limit := range limits {
			mac := hmac.New(sha256.New, []byte(s.localKey))
			mac.Write([]byte("local-attempt\x00" + limit.key))
			result, err := tx.Exec(ctx, `
    INSERT INTO publication_local_attempts(bucket,window_start,attempts)
    VALUES ($1,date_bin(interval '10 minutes', now(), timestamptz '2000-01-01 00:00:00+00'),1)
    ON CONFLICT (bucket) DO UPDATE SET
     window_start=excluded.window_start,
     attempts=CASE WHEN publication_local_attempts.window_start=excluded.window_start THEN publication_local_attempts.attempts+1 ELSE 1 END
    WHERE publication_local_attempts.window_start<excluded.window_start
       OR (publication_local_attempts.window_start=excluded.window_start AND publication_local_attempts.attempts<$2)`, mac.Sum(nil), limit.count)
			if err != nil {
				return err
			}
			if result.RowsAffected() == 0 {
				return ErrRateLimit
			}
		}
		return nil
	})
}

func (s *Service) RegisterLocal(ctx context.Context, username, password, client string) (LocalRegistration, error) {
	username, err := canonicalUsername(username)
	if err != nil {
		return LocalRegistration{}, err
	}
	if !validPassword(username, password) {
		return LocalRegistration{}, ErrPassword
	}
	if err := s.limitLocal(ctx, "register", client, username); err != nil {
		return LocalRegistration{}, err
	}
	salt, digest, err := makePassword(ctx, password)
	if err != nil {
		return LocalRegistration{}, err
	}
	var result LocalRegistration
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var account string
		if err := tx.QueryRow(ctx, `INSERT INTO publication_accounts(issuer,subject,role) VALUES ($1,gen_random_uuid()::text,'member') RETURNING id::text`, localIssuer).Scan(&account); err != nil {
			return err
		}
		result.Codes, err = saveLocalCredentials(ctx, tx, account, username, salt, digest)
		if err != nil {
			return err
		}
		result.Session, err = issueSession(ctx, tx, account, publication.Member, true)
		return err
	})
	return result, err
}

func saveLocalCredentials(ctx context.Context, tx pgx.Tx, account, username string, salt, digest []byte) ([]string, error) {
	insert, err := tx.Exec(ctx, `INSERT INTO publication_account_usernames(account_id,username)
        VALUES ($1,$2) ON CONFLICT DO NOTHING`, account, username)
	if err != nil {
		return nil, err
	}
	if insert.RowsAffected() == 0 {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM publication_account_usernames WHERE account_id=$1)`, account).Scan(&exists); err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrAccess
		}
		return nil, ErrUsernameTaken
	}
	if _, err := tx.Exec(ctx, `INSERT INTO publication_local_passwords(account_id,salt,password_hash) VALUES ($1,$2,$3)`, account, salt, digest); err != nil {
		return nil, err
	}
	return replaceRecoveryCodes(ctx, tx, account)
}

func replaceRecoveryCodes(ctx context.Context, tx pgx.Tx, account string) ([]string, error) {
	if _, err := tx.Exec(ctx, `DELETE FROM publication_recovery_codes WHERE account_id=$1`, account); err != nil {
		return nil, err
	}
	codes := make([]string, 8)
	for i := range codes {
		codes[i] = secret()
		if _, err := tx.Exec(ctx, `INSERT INTO publication_recovery_codes(account_id,code_hash) VALUES ($1,$2)`, account, hash(codes[i])); err != nil {
			return nil, err
		}
	}
	return codes, nil
}

func (s *Service) SignInLocal(ctx context.Context, username, password, client string) (Session, error) {
	username, err := canonicalUsername(username)
	if err != nil {
		username = ""
	}
	if err := s.limitLocal(ctx, "sign-in", client, username); err != nil {
		return Session{}, err
	}
	var salt, digest []byte
	var account string
	err = s.pool.QueryRow(ctx, `
 SELECT a.id::text,p.salt,p.password_hash
 FROM publication_account_usernames u
 JOIN publication_local_passwords p USING(account_id)
 JOIN publication_accounts a ON a.id=u.account_id
 WHERE u.username=$1 AND a.role IN ('member','author')`, username).Scan(&account, &salt, &digest)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Session{}, err
	}
	match, err := matchesPassword(ctx, password, salt, digest)
	if err != nil {
		return Session{}, err
	}
	if !match {
		return Session{}, ErrLogin
	}
	var session Session
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var role publication.Role
		err := tx.QueryRow(ctx, `SELECT role FROM publication_accounts WHERE id=$1 AND role IN ('member','author') FOR UPDATE`, account).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLogin
		}
		if err != nil {
			return err
		}
		var current []byte
		if err := tx.QueryRow(ctx, `SELECT password_hash FROM publication_local_passwords WHERE account_id=$1`, account).Scan(&current); err != nil {
			return err
		}
		if !hmac.Equal(current, digest) {
			return ErrLogin
		}
		session, err = issueSession(ctx, tx, account, role, true)
		return err
	})
	return session, err
}

func (s *Service) RecoverLocal(ctx context.Context, username, password, code, client string) error {
	username, err := canonicalUsername(username)
	if err != nil || !validSecret(code) {
		return ErrLogin
	}
	if !validPassword(username, password) {
		return ErrPassword
	}
	if err := s.limitLocal(ctx, "recover", client, username); err != nil {
		return err
	}
	salt, digest, err := makePassword(ctx, password)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var account string
		err := tx.QueryRow(ctx, `SELECT a.id::text FROM publication_accounts a JOIN publication_account_usernames u ON u.account_id=a.id
    WHERE u.username=$1 AND a.role IN ('member','author') FOR UPDATE OF a`, username).Scan(&account)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLogin
		}
		if err != nil {
			return err
		}
		used, err := tx.Exec(ctx, `DELETE FROM publication_recovery_codes WHERE account_id=$1 AND code_hash=$2`, account, hash(code))
		if err != nil {
			return err
		}
		if used.RowsAffected() == 0 {
			return ErrLogin
		}
		if _, err := tx.Exec(ctx, `UPDATE publication_local_passwords SET salt=$2,password_hash=$3 WHERE account_id=$1`, account, salt, digest); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM publication_sessions WHERE account_id=$1`, account)
		return err
	})
}

func (s *Service) PrivateUsername(ctx context.Context, token string) (string, error) {
	actor, err := s.Actor(ctx, token)
	if err != nil {
		return "", err
	}
	var username string
	err = s.pool.QueryRow(ctx, `SELECT username FROM publication_account_usernames WHERE account_id=$1`, strings.TrimPrefix(actor.ID, "account:")).Scan(&username)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return username, err
}

func (s *Service) AttachLocal(ctx context.Context, token, username, password, client string) ([]string, error) {
	username, err := canonicalUsername(username)
	if err != nil {
		return nil, err
	}
	if !validPassword(username, password) {
		return nil, ErrPassword
	}
	if err := s.limitLocal(ctx, "register", client, username); err != nil {
		return nil, err
	}
	salt, digest, err := makePassword(ctx, password)
	if err != nil {
		return nil, err
	}
	var codes []string
	err = s.withCurrentAccount(ctx, token, func(tx pgx.Tx, account string, role publication.Role, recent bool) error {
		if role == publication.Editor {
			return ErrAccess
		}
		if !recent {
			return ErrRecentSignIn
		}
		var err error
		codes, err = saveLocalCredentials(ctx, tx, account, username, salt, digest)
		return err
	})
	return codes, err
}

func (s *Service) withCurrentAccount(ctx context.Context, token string, action func(pgx.Tx, string, publication.Role, bool) error) error {
	actor, err := s.Actor(ctx, token)
	if err != nil {
		return err
	}
	account := strings.TrimPrefix(actor.ID, "account:")
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Serialize with password changes, role changes and account removal.
		var role publication.Role
		if err := tx.QueryRow(ctx, `SELECT role FROM publication_accounts WHERE id=$1 FOR UPDATE`, account).Scan(&role); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrSession
			}
			return err
		}
		var recent bool
		err := tx.QueryRow(ctx, `SELECT coalesce(authenticated_at > now()-interval '10 minutes',false)
   FROM publication_sessions WHERE token_hash=$1 AND account_id=$2 AND expires_at>now() AND role=$3`, hash(token), account, role).Scan(&recent)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSession
		}
		if err != nil {
			return err
		}
		return action(tx, account, role, recent)
	})
}

func (s *Service) RenewRecoveryCodes(ctx context.Context, token, password, client string) ([]string, error) {
	actor, err := s.Actor(ctx, token)
	if err != nil {
		return nil, err
	}
	if err := s.limitLocal(ctx, "renew", client, actor.ID); err != nil {
		return nil, err
	}
	var codes []string
	err = s.withCurrentAccount(ctx, token, func(tx pgx.Tx, account string, role publication.Role, _ bool) error {
		if role == publication.Editor {
			return ErrAccess
		}
		var salt, digest []byte
		err := tx.QueryRow(ctx, `SELECT salt,password_hash FROM publication_local_passwords WHERE account_id=$1`, account).Scan(&salt, &digest)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAccess
		}
		if err != nil {
			return err
		}
		match, err := matchesPassword(ctx, password, salt, digest)
		if err != nil {
			return err
		}
		if !match {
			return ErrLogin
		}
		codes, err = replaceRecoveryCodes(ctx, tx, account)
		return err
	})
	return codes, err
}

func (s *Service) ChangePassword(ctx context.Context, token, current, replacement, client string) (Session, error) {
	actor, err := s.Actor(ctx, token)
	if err != nil {
		return Session{}, err
	}
	if err = s.limitLocal(ctx, "change-password", client, actor.ID); err != nil {
		return Session{}, err
	}
	var session Session
	err = s.withCurrentAccount(ctx, token, func(tx pgx.Tx, account string, role publication.Role, _ bool) error {
		if role != publication.Member && role != publication.Author {
			return ErrAccess
		}
		var username string
		var salt, digest []byte
		err := tx.QueryRow(ctx, `SELECT u.username, p.salt, p.password_hash
			FROM publication_local_passwords p JOIN publication_account_usernames u USING (account_id)
			WHERE p.account_id=$1`, account).Scan(&username, &salt, &digest)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrAccess
		}
		if err != nil {
			return err
		}
		match, err := matchesPassword(ctx, current, salt, digest)
		if err != nil {
			return err
		}
		if !match {
			return ErrLogin
		}
		if !validPassword(username, replacement) {
			return ErrPassword
		}
		salt, digest, err = makePassword(ctx, replacement)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE publication_local_passwords SET salt=$2,password_hash=$3 WHERE account_id=$1`, account, salt, digest); err != nil {
			return err
		}
		if err := revokeSessions(ctx, tx, account); err != nil {
			return err
		}
		session, err = issueSession(ctx, tx, account, role, true)
		return err
	})
	return session, err
}

func (s *Service) EndAllSessions(ctx context.Context, token string) error {
	return s.withCurrentAccount(ctx, token, func(tx pgx.Tx, account string, _ publication.Role, _ bool) error {
		_, err := tx.Exec(ctx, `DELETE FROM publication_sessions WHERE account_id=$1`, account)
		return err
	})
}

func (s *Service) DeleteAccount(ctx context.Context, token string) error {
	return s.withCurrentAccount(ctx, token, func(tx pgx.Tx, account string, role publication.Role, recent bool) error {
		if role == publication.Editor {
			return ErrAccess
		}
		if !recent {
			return ErrRecentSignIn
		}
		// Keep other recipients' independent drafts while removing this account's attribution.
		actor := "account:" + account
		if _, err := tx.Exec(ctx, `UPDATE creator_intake SET submitted_by='deleted-account'
   WHERE submitted_by=$1 AND recipient_id IS NOT NULL AND recipient_id<>$2`, actor, account); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM creator_intake WHERE recipient_id=$1 OR submitted_by=$2 OR claimed_by=$2
    OR profile_slug IN (SELECT slug FROM catalog_creators WHERE owner_id=$2)`, account, actor); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM catalog_creators WHERE owner_id=$1`, actor); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM publication_accounts WHERE id=$1`, account)
		return err
	})
}
