// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEditorTarget = errors.New("account is not eligible for this editorial access change")

type EditorEntry struct {
	ID     string     `json:"id"`
	Status string     `json:"status"`
	Expiry *time.Time `json:"expiresAt,omitempty"`
}

func (s *Service) requireFounder(ctx context.Context, token string) error {
	actor, err := s.Actor(ctx, token)
	if err != nil {
		return err
	}
	if !actor.Founder || actor.Role != publication.Editor {
		return ErrAccess
	}
	return nil
}

func (s *Service) Editors(ctx context.Context, token string) ([]EditorEntry, error) {
	if s.staffPasswords {
		return nil, ErrAccess
	}
	if err := s.requireFounder(ctx, token); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id::text, CASE WHEN a.role='editor' THEN 'active' ELSE 'pending' END,
			CASE WHEN a.role<>'editor' THEN i.expires_at END
		FROM publication_accounts a
		LEFT JOIN publication_editor_invitations i ON i.account_id=a.id
		WHERE NOT a.is_founder AND (
			a.role='editor' OR (
				a.issuer=$1 AND a.role IN ('member','author') AND i.previous_role IS NULL AND i.expires_at>now()
			)
		)
		ORDER BY a.role<>'editor', a.id`, s.issuer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]EditorEntry, 0)
	for rows.Next() {
		var entry EditorEntry
		if err := rows.Scan(&entry.ID, &entry.Status, &entry.Expiry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func (s *Service) ChangeEditor(ctx context.Context, token, code string, invite bool) error {
	if s.staffPasswords {
		return ErrAccess
	}
	if err := s.requireFounder(ctx, token); err != nil {
		return err
	}
	var id pgtype.UUID
	if len(code) != 36 || id.Scan(strings.ToLower(code)) != nil || !id.Valid {
		return ErrEditorTarget
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var role publication.Role
		var issuer string
		err := tx.QueryRow(ctx, `
			SELECT role, issuer FROM publication_accounts WHERE id=$1 AND NOT is_founder FOR UPDATE`, id).Scan(&role, &issuer)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEditorTarget
		}
		if err != nil {
			return err
		}
		if invite {
			if issuer != s.issuer || (role != publication.Member && role != publication.Author) {
				return ErrEditorTarget
			}
			_, err := tx.Exec(ctx, `
				INSERT INTO publication_editor_invitations(account_id, expires_at) VALUES ($1, now()+interval '7 days')
				ON CONFLICT (account_id) DO UPDATE SET expires_at=excluded.expires_at, previous_role=NULL`, id)
			return err
		}
		var previousRole *string
		err = tx.QueryRow(ctx, `DELETE FROM publication_editor_invitations WHERE account_id=$1 RETURNING previous_role`, id).Scan(&previousRole)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if role != publication.Editor {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrEditorTarget
			}
			return nil
		}
		restore := "member"
		if previousRole != nil {
			restore = *previousRole
		}
		if _, err := tx.Exec(ctx, `UPDATE publication_accounts SET role=$2 WHERE id=$1`, id, restore); err != nil {
			return err
		}
		return revokeSessions(ctx, tx, id)
	})
}

// Called only after MFA in the dedicated staff sign-in, in the same transaction as session creation.
func acceptEditorInvitation(ctx context.Context, tx pgx.Tx, issuer, subject string) error {
	var id string
	var role publication.Role
	err := tx.QueryRow(ctx, `
		SELECT id::text, role FROM publication_accounts WHERE issuer=$1 AND subject=$2 FOR UPDATE`,
		issuer, subject).Scan(&id, &role)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && role == publication.Editor) {
		return nil
	}
	if err != nil {
		return err
	}
	if role != publication.Member && role != publication.Author {
		return ErrAccess
	}
	accepted, err := tx.Exec(ctx, `
		UPDATE publication_editor_invitations SET previous_role=$2
		WHERE account_id=$1 AND previous_role IS NULL AND expires_at>now()`, id, role)
	if err != nil || accepted.RowsAffected() == 0 {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE publication_accounts SET role='editor' WHERE id=$1`, id); err != nil {
		return err
	}
	return revokeSessions(ctx, tx, id)
}

func revokeSessions(ctx context.Context, tx pgx.Tx, account any) error {
	_, err := tx.Exec(ctx, `DELETE FROM publication_sessions WHERE account_id=$1`, account)
	return err
}

// Assign provisions the one founder and supports legacy direct role setup before provisioning.
func Assign(ctx context.Context, pool *pgxpool.Pool, issuer, subject, role string) error {
	if !validIssuer(issuer) || !validSubject(subject) || !slices.Contains([]string{"author", "editor", "disabled", "founder"}, role) {
		return errors.New("provide a valid issuer, OIDC subject and role (author, editor, disabled or founder)")
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7261415921)`); err != nil {
			return err
		}
		var founderIssuer, founderSubject string
		err := tx.QueryRow(ctx, `SELECT issuer, subject FROM publication_accounts WHERE is_founder`).Scan(&founderIssuer, &founderSubject)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		founderExists := err == nil
		if founderExists && role == "founder" {
			if issuer == founderIssuer && subject == founderSubject {
				return nil
			}
			return errors.New("a founder is already provisioned")
		}
		if founderExists && role == "editor" {
			return errors.New("editorial access is managed by the founder")
		}
		dbRole := role
		if role == "founder" {
			dbRole = "editor"
		}
		var account string
		err = tx.QueryRow(ctx, `
			INSERT INTO publication_accounts(issuer, subject, role, is_founder) VALUES ($1, $2, $3, $4)
			ON CONFLICT (issuer, subject) DO UPDATE SET role=excluded.role, is_founder=excluded.is_founder
			WHERE NOT publication_accounts.is_founder AND (NOT $5 OR publication_accounts.role<>'editor')
			RETURNING id::text`, issuer, subject, dbRole, role == "founder", founderExists).Scan(&account)
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("editorial access is managed by the founder and the founder account is permanent")
		}
		if err != nil {
			return fmt.Errorf("assign account access: %w", err)
		}
		return revokeSessions(ctx, tx, account)
	})
}
