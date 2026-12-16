// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const staffIssuer = "queerqueergo:staff-password"

type StaffInvitation struct {
	Password string    `json:"password"`
	Expiry   time.Time `json:"expiresAt"`
}

type StaffEntry struct {
	Email  string     `json:"email"`
	Status string     `json:"status"`
	Expiry *time.Time `json:"expiresAt,omitempty"`
}

func staffEmail(address string) (string, error) {
	email, err := emailAddress(address)
	return strings.ToLower(email), err
}

func issueStaffInvitation(ctx context.Context, tx pgx.Tx, email, id string) (StaffInvitation, error) {
	invite := StaffInvitation{Password: secret(), Expiry: time.Now().UTC().Add(24 * time.Hour)}
	salt, digest, err := makePassword(ctx, invite.Password)
	if err != nil {
		return StaffInvitation{}, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO publication_staff_credentials(email, account_id, salt, password_hash, temporary_until)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (account_id) DO UPDATE SET
			salt=excluded.salt, password_hash=excluded.password_hash, temporary_until=excluded.temporary_until`,
		email, id, salt, digest, invite.Expiry)
	if err != nil {
		return StaffInvitation{}, err
	}
	return invite, revokeSessions(ctx, tx, id)
}

// BootstrapStaffFounder preserves the existing founder identity, including on password reissue.
func BootstrapStaffFounder(ctx context.Context, pool *pgxpool.Pool, address string) (StaffInvitation, error) {
	email, err := staffEmail(address)
	if err != nil {
		return StaffInvitation{}, err
	}
	var invite StaffInvitation
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7261415921)`); err != nil {
			return err
		}
		var id string
		err := tx.QueryRow(ctx, `SELECT id::text FROM publication_accounts WHERE is_founder`).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `
				INSERT INTO publication_accounts(issuer, subject, role, is_founder)
				VALUES ($1,$2,'editor',true) RETURNING id::text`, staffIssuer, secret()).Scan(&id)
		}
		if err != nil {
			return err
		}
		var bound string
		err = tx.QueryRow(ctx, `SELECT email FROM publication_staff_credentials WHERE account_id=$1`, id).Scan(&bound)
		if err == nil && bound != email {
			return errors.New("QQG_FOUNDER_EMAIL differs from the founder's existing email")
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		invite, err = issueStaffInvitation(ctx, tx, email, id)
		return err
	})
	if err != nil {
		return StaffInvitation{}, err
	}
	return invite, nil
}

func (s *Service) StaffSignIn(ctx context.Context, address, password, replacement, client string, activate bool) (Session, error) {
	if !s.staffPasswords {
		return Session{}, ErrAccess
	}
	email, err := staffEmail(address)
	if err != nil {
		return Session{}, ErrLogin
	}
	if err := s.limitLocal(ctx, "staff-password", client, email); err != nil {
		return Session{}, err
	}
	if activate && (replacement == password || !validPasswordAtLeast(email, replacement, 15)) {
		return Session{}, ErrPassword
	}
	var session Session
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id string
		var salt, digest []byte
		var pending bool
		err := tx.QueryRow(ctx, `
			SELECT a.id::text, c.salt, c.password_hash, c.temporary_until IS NOT NULL
			FROM publication_staff_credentials c JOIN publication_accounts a ON a.id=c.account_id
			WHERE c.email=$1 AND a.role='editor' AND (c.temporary_until IS NULL OR c.temporary_until>now())
			FOR UPDATE OF c`, email).Scan(&id, &salt, &digest, &pending)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		matches, err := matchesPassword(ctx, password, salt, digest)
		if err != nil {
			return err
		}
		if !matches || activate != pending {
			return ErrLogin
		}
		if activate {
			salt, digest, err = makePassword(ctx, replacement)
			if err != nil {
				return err
			}
			result, err := tx.Exec(ctx, `
				UPDATE publication_staff_credentials SET salt=$2, password_hash=$3, temporary_until=NULL
				WHERE account_id=$1 AND temporary_until>clock_timestamp()`, id, salt, digest)
			if err != nil {
				return err
			}
			if result.RowsAffected() != 1 {
				return ErrLogin
			}
		}
		session, err = issueSession(ctx, tx, id, publication.Editor, true)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE publication_sessions SET staff_auth=true WHERE token_hash=$1`, hash(session.Token))
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return session, nil
}

func (s *Service) StaffEditors(ctx context.Context, token string) ([]StaffEntry, error) {
	if !s.staffPasswords {
		return nil, ErrAccess
	}
	if err := s.requireFounder(ctx, token); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT c.email, CASE WHEN c.temporary_until IS NULL THEN 'active'
			WHEN c.temporary_until>now() THEN 'pending' ELSE 'expired' END, c.temporary_until
		FROM publication_staff_credentials c JOIN publication_accounts a ON a.id=c.account_id
		WHERE NOT a.is_founder ORDER BY c.email`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]StaffEntry, 0)
	for rows.Next() {
		var entry StaffEntry
		if err := rows.Scan(&entry.Email, &entry.Status, &entry.Expiry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func (s *Service) ChangeStaffEditor(ctx context.Context, token, address, action string) (StaffInvitation, error) {
	if !s.staffPasswords {
		return StaffInvitation{}, ErrAccess
	}
	if err := s.requireFounder(ctx, token); err != nil {
		return StaffInvitation{}, err
	}
	email, err := staffEmail(address)
	if err != nil {
		return StaffInvitation{}, err
	}
	var invite StaffInvitation
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Serialize management with founder recovery and recheck the session after taking the lock.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7261415921)`); err != nil {
			return err
		}
		var founderEmail string
		err := tx.QueryRow(ctx, `
			SELECT c.email FROM publication_sessions s JOIN publication_accounts a ON a.id=s.account_id
			JOIN publication_staff_credentials c ON c.account_id=a.id
			WHERE s.token_hash=$1 AND s.staff_auth AND s.expires_at>now()
				AND a.is_founder AND c.temporary_until IS NULL`, hash(token)).Scan(&founderEmail)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSession
		}
		if err != nil {
			return err
		}
		if founderEmail == email {
			return ErrEditorTarget
		}
		var id string
		err = tx.QueryRow(ctx, `SELECT account_id::text FROM publication_staff_credentials WHERE email=$1 FOR UPDATE`, email).Scan(&id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		switch action {
		case "invite":
			if id != "" {
				return ErrEditorTarget
			}
			if err := tx.QueryRow(ctx, `
				INSERT INTO publication_accounts(issuer,subject,role) VALUES ($1,$2,'editor')
				RETURNING id::text`, staffIssuer, secret()).Scan(&id); err != nil {
				return err
			}
		case "reset":
			if id == "" {
				return ErrEditorTarget
			}
		case "revoke":
			if id == "" {
				return ErrEditorTarget
			}
			if _, err := tx.Exec(ctx, `DELETE FROM publication_staff_credentials WHERE account_id=$1`, id); err != nil {
				return err
			}
			return revokeSessions(ctx, tx, id)
		default:
			return ErrEditorTarget
		}
		invite, err = issueStaffInvitation(ctx, tx, email, id)
		return err
	})
	if err != nil {
		return StaffInvitation{}, err
	}
	return invite, nil
}
