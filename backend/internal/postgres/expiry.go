// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PruneExpiredCredentials enforces existing expiry periods even without sign-in traffic.
func PruneExpiredCredentials(ctx context.Context, pool *pgxpool.Pool) error {
	batch := []string{
		`DELETE FROM editorial_publication_previews WHERE expires_at<=now()`,
		`DELETE FROM editorial_publication_transfers WHERE expires_at<=now()`,
		`UPDATE editorial_publication_consent SET image=NULL WHERE remove_after<=now() AND image IS NOT NULL`,
		`UPDATE publication_staff_credentials SET salt=NULL, password_hash=NULL
			WHERE temporary_until<=now() AND password_hash IS NOT NULL`,
		`DELETE FROM publication_sessions WHERE expires_at <= now()`,
		`DELETE FROM publication_login_attempts WHERE expires_at <= now()`,
		`DELETE FROM publication_email_codes WHERE issued_at <= now()-interval '1 hour'`,
		`DELETE FROM publication_local_attempts WHERE window_start < now()-interval '10 minutes'`,
		`DELETE FROM publication_editor_invitations WHERE previous_role IS NULL AND expires_at <= now()`,
		`UPDATE creator_intake SET state=CASE WHEN state='invited' THEN 'closed' ELSE state END,
			token_hash=NULL, expires_at=NULL WHERE expires_at <= now()`,
	}
	for _, query := range batch {
		if _, err := pool.Exec(ctx, query); err != nil {
			return err
		}
	}
	return nil
}
