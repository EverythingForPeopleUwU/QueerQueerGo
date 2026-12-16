// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/publication"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Publication struct {
	pool          *pgxpool.Pool
	accountOwners bool
}

func NewPublication(pool *pgxpool.Pool) *Publication { return &Publication{pool: pool} }

func NewAccountPublication(pool *pgxpool.Pool) *Publication {
	return &Publication{pool: pool, accountOwners: true}
}

const latestPublication = `
	SELECT c.slug, c.owner_id, c.visibility, c.published_revision,
	       COALESCE((SELECT origin FROM creator_intake WHERE profile_slug = c.slug ORDER BY id LIMIT 1), 'self'),
	       r.revision, r.state, r.fields, r.consent_at, r.decided_at, r.decided_by, r.reason, r.platform_verified
	FROM catalog_creators c
	JOIN LATERAL (
	    SELECT revision, state, fields, consent_at, decided_at, decided_by, reason, platform_verified
	    FROM catalog_profile_revisions WHERE creator_slug = c.slug ORDER BY revision DESC LIMIT 1
	) r ON true`

func (s *Publication) Create(ctx context.Context, p publication.Profile) (publication.Profile, error) {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if s.accountOwners {
			if err := lockMember(ctx, tx, p.OwnerID); err != nil {
				return err
			}
		}
		return insertPublication(ctx, tx, p)
	})
	return p, err
}

func insertPublication(ctx context.Context, tx pgx.Tx, p publication.Profile) error {
	f := p.Revision.Fields
	result, err := tx.Exec(ctx, `
		INSERT INTO catalog_creators (slug, owner_id, visibility, name, description, about, languages, topics, platforms, cover)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (slug) DO NOTHING`,
		p.Slug, p.OwnerID, p.Visibility, f.Name, f.Description, f.About, f.Languages, f.Topics, f.Platforms, f.Cover)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return publication.ErrConflict
	}
	return saveRevision(ctx, tx, p)
}

func (s *Publication) ListOwned(ctx context.Context, owner string) ([]publication.Profile, error) {
	rows, err := s.pool.Query(ctx, latestPublication+` WHERE c.owner_id = $1 ORDER BY c.slug`, owner)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPublication)
}

func (s *Publication) ListSubmitted(ctx context.Context) ([]publication.Profile, error) {
	rows, err := s.pool.Query(ctx, latestPublication+` WHERE r.state = 'submitted' AND (c.owner_id LIKE 'account:%') = $1 ORDER BY r.consent_at, c.slug`, s.accountOwners)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanPublication)
}

func (s *Publication) Find(ctx context.Context, slug string) (publication.Profile, error) {
	return findPublication(ctx, s.pool, slug)
}

func (s *Publication) Update(ctx context.Context, slug string, change func(*publication.Profile) error) (publication.Profile, error) {
	var p publication.Profile
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var locked string
		// Serialize updates before reading the latest revision, including updates that only insert a revision.
		err := tx.QueryRow(ctx, `SELECT slug FROM catalog_creators WHERE slug = $1 AND (owner_id LIKE 'account:%') = $2 FOR UPDATE`, slug, s.accountOwners).Scan(&locked)
		if errors.Is(err, pgx.ErrNoRows) {
			return publication.ErrNotFound
		}
		if err != nil {
			return err
		}
		p, err = findPublication(ctx, tx, slug)
		if err != nil {
			return err
		}
		oldVisibility, oldPublished := p.Visibility, p.PublishedRevision
		if err := change(&p); err != nil {
			return err
		}
		if err := saveRevision(ctx, tx, p); err != nil {
			return err
		}
		if p.PublishedRevision != nil && (oldPublished == nil || *p.PublishedRevision != *oldPublished) {
			return projectPublishedRevision(ctx, tx, p)
		}
		if p.Visibility != oldVisibility {
			_, err := tx.Exec(ctx, `UPDATE catalog_creators SET visibility=$2 WHERE slug=$1`, p.Slug, p.Visibility)
			return err
		}
		return nil
	})
	if err != nil {
		return publication.Profile{}, fmt.Errorf("update profile revision: %w", err)
	}
	return p, nil
}

func projectPublishedRevision(ctx context.Context, tx pgx.Tx, p publication.Profile) error {
	f := p.Revision.Fields
	_, err := tx.Exec(ctx, `
		UPDATE catalog_creators SET visibility=$2, published_revision=$3, name=$4, description=$5, about=$6,
		    languages=$7, topics=$8, platforms=$9, cover=$10, public_link=$11 WHERE slug=$1`,
		p.Slug, p.Visibility, p.PublishedRevision, f.Name, f.Description, f.About, f.Languages, f.Topics, f.Platforms, f.Cover, f.Link)
	return err
}

func findPublication(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, slug string) (publication.Profile, error) {
	rows, err := db.Query(ctx, latestPublication+` WHERE c.slug = $1`, slug)
	if err != nil {
		return publication.Profile{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, scanPublication)
	if errors.Is(err, pgx.ErrNoRows) {
		return publication.Profile{}, publication.ErrNotFound
	}
	return p, err
}

func scanPublication(row pgx.CollectableRow) (publication.Profile, error) {
	var p publication.Profile
	r := &p.Revision
	err := row.Scan(&p.Slug, &p.OwnerID, &p.Visibility, &p.PublishedRevision, &p.Origin,
		&r.Number, &r.State, &r.Fields, &r.ConsentAt, &r.DecidedAt, &r.DecidedBy, &r.Reason, &r.PlatformVerified)
	return p, err
}

func saveRevision(ctx context.Context, tx pgx.Tx, p publication.Profile) error {
	r := p.Revision
	_, err := tx.Exec(ctx, `
		INSERT INTO catalog_profile_revisions (creator_slug, revision, fields, state, consent_at, decided_at, decided_by, reason, platform_verified)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (creator_slug, revision) DO UPDATE SET
		    state=EXCLUDED.state, consent_at=EXCLUDED.consent_at, decided_at=EXCLUDED.decided_at,
		    decided_by=EXCLUDED.decided_by, reason=EXCLUDED.reason, platform_verified=EXCLUDED.platform_verified`,
		p.Slug, r.Number, r.Fields, r.State, r.ConsentAt, r.DecidedAt, r.DecidedBy, r.Reason, r.PlatformVerified)
	return err
}
