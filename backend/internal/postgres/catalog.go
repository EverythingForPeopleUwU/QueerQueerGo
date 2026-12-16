// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Catalog struct {
	pool *pgxpool.Pool
}

func NewCatalog(pool *pgxpool.Pool) *Catalog {
	return &Catalog{pool: pool}
}

func (s *Catalog) PublicationOptions(ctx context.Context) (catalog.Facets, error) {
	var options catalog.Facets
	err := s.pool.QueryRow(ctx, `
		WITH options(kind, label) AS (
			SELECT kind, label FROM publication_form_options
			UNION SELECT 'language', unnest(languages) FROM catalog_creators WHERE visibility='published'
			UNION SELECT 'topic', unnest(topics) FROM catalog_creators WHERE visibility='published'
			UNION SELECT 'platform', unnest(platforms) FROM catalog_creators WHERE visibility='published'
		)
		SELECT
			ARRAY(SELECT label FROM options WHERE kind='language' ORDER BY label COLLATE "C"),
			ARRAY(SELECT label FROM options WHERE kind='topic' ORDER BY label COLLATE "C"),
			ARRAY(SELECT label FROM options WHERE kind='platform' ORDER BY label COLLATE "C")
	`).Scan(&options.Languages, &options.Topics, &options.Platforms)
	return options, err
}

const creatorColumns = `c.slug, c.name, c.description, c.languages, c.topics, c.platforms, c.cover, COALESCE(w.title, ''), c.public_link,
	COALESCE((SELECT r.fields->'socialLinks' FROM catalog_profile_revisions r
		WHERE r.creator_slug=c.slug AND r.revision=c.published_revision), '[]'::jsonb)`

func creatorFields(c *catalog.Creator) []any {
	return []any{&c.Slug, &c.Name, &c.Description, &c.Languages, &c.Topics, &c.Platforms, &c.Cover, &c.FeaturedTitle, &c.Link, &c.SocialLinks}
}

func scanCreator(row pgx.CollectableRow) (catalog.Creator, error) {
	var creator catalog.Creator
	err := row.Scan(creatorFields(&creator)...)
	return creator, err
}

func (s *Catalog) List(ctx context.Context, filter catalog.Filter) (catalog.Result, error) {
	var result catalog.Result
	terms := strings.Fields(filter.Query)
	// The grid and its filter options should come from the same database snapshot.
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT `+creatorColumns+`
			FROM catalog_creators c
			LEFT JOIN catalog_featured_works w ON w.creator_slug = c.slug
			WHERE c.visibility = 'published'
			  AND ($2 = '' OR EXISTS (SELECT FROM unnest(c.languages) AS value WHERE catalog_fold(value) = catalog_fold($2)))
			  AND ($3 = '' OR EXISTS (SELECT FROM unnest(c.topics) AS value WHERE catalog_fold(value) = catalog_fold($3)))
			  AND ($4 = '' OR EXISTS (SELECT FROM unnest(c.platforms) AS value WHERE catalog_fold(value) = catalog_fold($4)))
			  AND NOT EXISTS (
			       SELECT FROM unnest($1::text[]) AS term
			       WHERE strpos(catalog_fold(concat_ws(' ', c.name, c.description, array_to_string(c.topics, ' '))), catalog_fold(term)) = 0
			  )
			ORDER BY c.position, c.slug COLLATE "C"`, terms, filter.Language, filter.Topic, filter.Platform)
		if err != nil {
			return err
		}
		result.Creators, err = pgx.CollectRows(rows, scanCreator)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT
			    ARRAY(SELECT DISTINCT item COLLATE "C" FROM catalog_creators c, unnest(c.languages) AS item WHERE c.visibility = 'published' ORDER BY 1),
			    ARRAY(SELECT DISTINCT item COLLATE "C" FROM catalog_creators c, unnest(c.topics) AS item WHERE c.visibility = 'published' ORDER BY 1),
			    ARRAY(SELECT DISTINCT item COLLATE "C" FROM catalog_creators c, unnest(c.platforms) AS item WHERE c.visibility = 'published' ORDER BY 1),
			    COALESCE((SELECT title FROM catalog_collections WHERE slug = $1), '')`, featuredSlug).
			Scan(&result.Facets.Languages, &result.Facets.Topics, &result.Facets.Platforms, &result.CollectionTitle)
	})
	if err != nil {
		return catalog.Result{}, fmt.Errorf("list catalog creators: %w", err)
	}
	return result, nil
}

func (s *Catalog) Find(ctx context.Context, slug string) (catalog.Profile, bool, error) {
	var profile catalog.Profile
	var work catalog.Work
	var hasWork bool
	fields := append(creatorFields(&profile.Creator), &profile.About, &hasWork, &work.Title, &work.Format, &work.Summary, &work.Cover, &work.Paragraphs)
	err := s.pool.QueryRow(ctx, `
		SELECT `+creatorColumns+`, c.about, w.creator_slug IS NOT NULL,
		       COALESCE(w.title, ''), COALESCE(w.format, ''), COALESCE(w.summary, ''), COALESCE(w.cover, ''), w.paragraphs
		FROM catalog_creators c
		LEFT JOIN catalog_featured_works w ON w.creator_slug = c.slug
		WHERE c.slug = $1 AND c.visibility = 'published'`, slug).Scan(fields...)
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Profile{}, false, nil
	}
	if err != nil {
		return catalog.Profile{}, false, fmt.Errorf("read creator profile: %w", err)
	}
	if hasWork {
		profile.Work = &work
	}
	return profile, true, nil
}

func (s *Catalog) FeaturedCollection(ctx context.Context) (catalog.Collection, bool, error) {
	var collection catalog.Collection
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT title, description FROM catalog_collections WHERE slug = $1`, featuredSlug).
			Scan(&collection.Title, &collection.Description); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT `+creatorColumns+`
			FROM catalog_collection_members m
			JOIN catalog_creators c ON c.slug = m.creator_slug
			LEFT JOIN catalog_featured_works w ON w.creator_slug = c.slug
			WHERE m.collection_slug = $1 AND c.visibility = 'published'
			ORDER BY m.position`, featuredSlug)
		if err != nil {
			return err
		}
		collection.Creators, err = pgx.CollectRows(rows, scanCreator)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Collection{}, false, nil
	}
	if err != nil {
		return catalog.Collection{}, false, fmt.Errorf("read featured collection: %w", err)
	}
	return collection, true, nil
}
