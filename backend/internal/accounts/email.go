// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/mail"
	"net/netip"
	"strings"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
)

const emailIssuer = "queerqueergo:email"

var (
	ErrRateLimit = errors.New("email sign-in temporarily throttled")
	ErrEmail     = errors.New("invalid email address")
)

type EmailConfig struct {
	Key  string
	Send func(context.Context, string, string) error
}

func emailAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	for _, r := range address {
		if r < 33 || r > 126 {
			return "", ErrEmail
		}
	}
	parsed, err := mail.ParseAddress(address)
	local, domain, found := strings.Cut(address, "@")
	if err != nil || len(address) > 254 || len(local) > 64 || parsed.Address != address ||
		!found || strings.ContainsAny(local, "\"\\") || !strings.Contains(domain, ".") {
		return "", ErrEmail
	}
	return local + "@" + strings.ToLower(domain), nil
}

func clientNetwork(client string) (string, error) {
	addr, err := netip.ParseAddr(client)
	if err != nil || addr.Zone() != "" {
		return "", ErrAccess
	}
	addr = addr.Unmap()
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String(), nil
	}
	return addr.String(), nil
}

func (s *Service) emailMAC(purpose, value string) []byte {
	mac := hmac.New(sha256.New, []byte(s.email.Key))
	mac.Write([]byte(purpose))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return mac.Sum(nil)
}

func (s *Service) SendEmailCode(ctx context.Context, address, client, previous string) (string, error) {
	if s.email == nil {
		return "", ErrAccess
	}
	address, err := emailAddress(address)
	if err != nil {
		return "", err
	}
	network, err := clientNetwork(client)
	if err != nil {
		return "", err
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code, attempt := fmt.Sprintf("%06d", number.Int64()), secret()
	addressHash := s.emailMAC("address", strings.ToLower(address))
	clientHash := s.emailMAC("network", network)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Keep all quotas consistent across concurrent requests and API processes.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(63428405016)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM publication_email_codes WHERE issued_at <= now()-interval '1 hour'`); err != nil {
			return err
		}
		var total, perAddress, perClient int
		var tooSoon bool
		err := tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE address_hash=$1),
			count(*) FILTER (WHERE client_hash=$2),
			coalesce(bool_or(issued_at > now()-interval '1 minute') FILTER (WHERE address_hash=$1), false)
			FROM publication_email_codes`, addressHash, clientHash).Scan(&total, &perAddress, &perClient, &tooSoon)
		if err != nil {
			return err
		}
		if tooSoon || perAddress >= 5 || perClient >= 20 || total >= 300 {
			return ErrRateLimit
		}
		if validSecret(previous) {
			if _, err := tx.Exec(ctx, `UPDATE publication_email_codes SET consumed=true WHERE token_hash=$1`, hash(previous)); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO publication_email_codes (token_hash, address_hash, client_hash, code_mac)
			VALUES ($1,$2,$3,$4)`, hash(attempt), addressHash, clientHash, s.emailMAC("code", attempt+address+code))
		return err
	})
	if err != nil {
		return "", err
	}
	if err := s.email.Send(ctx, address, code); err != nil {
		// SMTP replies may contain recipient addresses or infrastructure details.
		slog.Warn("SMTP could not deliver a sign-in code")
		// Keep the failed attempt in the rate-limit accounting, but invalidate its code.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		if _, updateErr := s.pool.Exec(cleanup, `UPDATE publication_email_codes SET consumed=true WHERE token_hash=$1`, hash(attempt)); updateErr != nil {
			slog.Warn("could not invalidate undelivered sign-in code")
		}
		return "", errors.New("could not send sign-in code")
	}
	return attempt, nil
}

func (s *Service) VerifyEmailCode(ctx context.Context, address, attempt, code string) (Session, error) {
	if s.email == nil {
		return Session{}, ErrAccess
	}
	address, err := emailAddress(address)
	if err != nil || !validSecret(attempt) || len(code) != 6 || strings.IndexFunc(code, func(r rune) bool {
		return r < '0' || r > '9'
	}) >= 0 {
		return Session{}, ErrLogin
	}
	var session Session
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var expected []byte
		err := tx.QueryRow(ctx, `SELECT code_mac FROM publication_email_codes WHERE token_hash=$1 AND address_hash=$2
			AND expires_at > now() AND failures < 5 AND NOT consumed FOR UPDATE`,
			hash(attempt), s.emailMAC("address", strings.ToLower(address))).Scan(&expected)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if !hmac.Equal(expected, s.emailMAC("code", attempt+address+code)) {
			_, err = tx.Exec(ctx, `UPDATE publication_email_codes SET failures=failures+1 WHERE token_hash=$1`, hash(attempt))
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE publication_email_codes SET consumed=true WHERE token_hash=$1`, hash(attempt)); err != nil {
			return err
		}
		session, err = createSession(ctx, tx, emailIssuer, address, func(role publication.Role) bool {
			return role == publication.Member
		})
		if errors.Is(err, ErrAccess) {
			return nil
		}
		return err
	})
	if err != nil {
		return Session{}, err
	}
	if session.Token == "" {
		return Session{}, ErrLogin
	}
	return session, nil
}
