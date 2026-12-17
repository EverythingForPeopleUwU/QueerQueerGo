// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Intake) InviteEditorialTransfer(ctx context.Context, actor publication.Actor, id, recipient pgtype.UUID) (Invitation, error) {
	if !editor(actor) {
		return Invitation{}, publication.ErrForbidden
	}
	var raw [32]byte
	rand.Read(raw[:])
	code := base64.RawURLEncoding.EncodeToString(raw[:])
	digest := sha256.Sum256([]byte(code))
	expires := time.Now().UTC().Add(7 * 24 * time.Hour)
	result, err := s.pool.Exec(ctx, `INSERT INTO editorial_publication_transfers(intake_id,recipient_id,token_hash,expires_at)
 SELECT e.intake_id,a.id,$3,$4 FROM editorial_publication_consent e
 JOIN catalog_creators c ON c.slug=e.creator_slug
 JOIN publication_accounts a ON a.id=$2 AND a.role IN ('member','author')
 WHERE e.intake_id=$1 AND c.owner_id='editorial:' || e.intake_id::text AND c.visibility='published'
 ON CONFLICT (intake_id) DO UPDATE SET recipient_id=excluded.recipient_id,token_hash=excluded.token_hash,expires_at=excluded.expires_at`, id, recipient, digest[:], expires)
	if err != nil {
		return Invitation{}, err
	}
	if result.RowsAffected() == 0 {
		return Invitation{}, ErrIntakeRecipient
	}
	return Invitation{Code: code, ExpiresAt: expires}, nil
}

func (s *Intake) CancelEditorialTransfer(ctx context.Context, actor publication.Actor, id pgtype.UUID) error {
	if !editor(actor) {
		return publication.ErrForbidden
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM editorial_publication_transfers WHERE intake_id=$1`, id)
	return err
}

const transferTarget = ` FROM editorial_publication_transfers t
 JOIN editorial_publication_consent e ON e.intake_id=t.intake_id
 JOIN catalog_creators c ON c.slug=e.creator_slug
 JOIN creator_intake i ON i.id=e.intake_id
 WHERE t.token_hash=$1 AND t.expires_at>now() AND 'account:' || t.recipient_id::text=$2
 AND c.owner_id='editorial:' || e.intake_id::text AND c.visibility='published'`

func (s *Intake) inspectTransfer(ctx context.Context, actor publication.Actor, digest []byte) (IntakeRecord, error) {
	var r IntakeRecord
	err := s.pool.QueryRow(ctx, `SELECT e.intake_id::text,c.slug,i.fields`+transferTarget, digest, actor.ID).Scan(&r.ID, &r.ProfileSlug, &r.Fields)
	r.Transfer = true
	return r, intakeError(err)
}

func (s *Intake) respondTransfer(ctx context.Context, actor publication.Actor, digest []byte, accept bool) (string, error) {
	var slug string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockMember(ctx, tx, actor.ID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `SELECT e.intake_id::text,c.slug`+transferTarget+` FOR UPDATE OF t,c`, digest, actor.ID).Scan(&id, &slug); err != nil {
			return intakeError(err)
		}
		if accept {
			if _, err := tx.Exec(ctx, `UPDATE catalog_creators SET owner_id=$2 WHERE slug=$1`, slug, actor.ID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `DELETE FROM editorial_publication_transfers WHERE intake_id=$1`, id)
		return err
	})
	return slug, err
}
