// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Intake) PublishWithConsent(ctx context.Context, actor publication.Actor, id pgtype.UUID,
	fields publication.Fields, confirmed bool, upload string) (string, error) {
	if !editor(actor) {
		return "", publication.ErrForbidden
	}
	if !confirmed || !fields.HasVerificationContact() || !fields.Normalize() {
		return "", publication.ErrInvalid
	}
	key, err := profileLink(fields.Link)
	if err != nil {
		return "", err
	}
	image, ok := publication.ConsentProof(upload)
	if !ok {
		return "", publication.ErrInvalid
	}
	var slug string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 1))`, key); err != nil {
			return err
		}
		var alreadyPublished bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM editorial_publication_consent e JOIN creator_intake i ON i.id=e.intake_id
			WHERE i.link_key=$1 AND e.remove_after IS NULL
		)`, key).Scan(&alreadyPublished); err != nil {
			return err
		}
		if alreadyPublished {
			return publication.ErrConflict
		}
		var idText string
		if id.Valid {
			if err := tx.QueryRow(ctx, `
				UPDATE creator_intake SET state='closed', token_hash=NULL, expires_at=NULL, recipient_id=NULL, fields=$2, link_key=$3
				WHERE id=$1 AND state IN ('suggested','invited') RETURNING id::text`, id, fields, key).Scan(&idText); err != nil {
				return intakeError(err)
			}
		} else {
			if err := tx.QueryRow(ctx, `
				INSERT INTO creator_intake(origin,state,fields,link_key,submitted_by)
				VALUES ('editor','closed',$1,$2,$3) RETURNING id::text`, fields, key, actor.ID).Scan(&idText); err != nil {
				return err
			}
		}
		slug = "creator-" + strings.ReplaceAll(idText, "-", "")
		now := time.Now().UTC()
		version := 1
		profile := publication.Profile{
			Slug: slug, OwnerID: "editorial:" + idText, Visibility: publication.Published,
			PublishedRevision: &version, Revision: publication.Revision{
				Number: version, Fields: fields, State: publication.Approved, ConsentAt: &now,
				DecidedAt: &now, DecidedBy: actor.ID, PlatformVerified: true,
			},
		}
		if err := insertPublication(ctx, tx, profile); err != nil {
			return err
		}
		if err := projectPublishedRevision(ctx, tx, profile); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO editorial_publication_consent(intake_id,creator_slug,revision,image)
			VALUES ($1,$2,$3,$4)`, idText, slug, version, image)
		return err
	})
	return slug, err
}

func (s *Intake) EditorialConsent(ctx context.Context, actor publication.Actor, id pgtype.UUID) ([]byte, error) {
	if !editor(actor) {
		return nil, publication.ErrForbidden
	}
	var image []byte
	err := s.pool.QueryRow(ctx, `
		SELECT image FROM editorial_publication_consent
		WHERE intake_id=$1 AND image IS NOT NULL AND (remove_after IS NULL OR remove_after>now())`, id).Scan(&image)
	return image, intakeError(err)
}

func (s *Intake) HideEditorialPublication(ctx context.Context, actor publication.Actor, id pgtype.UUID) error {
	if !editor(actor) {
		return publication.ErrForbidden
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var slug string
		err := tx.QueryRow(ctx, `
			UPDATE editorial_publication_consent SET remove_after=COALESCE(remove_after,now()+interval '30 days')
			WHERE intake_id=$1 RETURNING creator_slug`, id).Scan(&slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return publication.ErrNotFound
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE catalog_creators SET visibility='hidden' WHERE slug=$1`, slug)
		return err
	})
}
