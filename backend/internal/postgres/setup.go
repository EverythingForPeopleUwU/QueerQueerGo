// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/EverythingForPeopleUwU/QueerQueerGo/backend/internal/catalog"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const featuredSlug = "featured"

//go:embed migrations/*.sql
var migrations embed.FS

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("set QQG_DATABASE_URL to connect to PostgreSQL")
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, errors.New("invalid QQG_DATABASE_URL")
	}
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Hold the lock until commit so concurrent setup runs cannot apply a migration twice.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7261415920)`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS catalog_schema_migrations (version text PRIMARY KEY)`); err != nil {
			return err
		}
		for _, file := range files {
			var applied bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM catalog_schema_migrations WHERE version = $1)`, file).Scan(&applied); err != nil {
				return err
			}
			if applied {
				continue
			}
			script, err := migrations.ReadFile(file)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(script)); err != nil {
				return fmt.Errorf("apply %s: %w", file, err)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO catalog_schema_migrations (version) VALUES ($1)`, file); err != nil {
				return err
			}
		}
		return nil
	})
}

func SeedDemo(ctx context.Context, pool *pgxpool.Pool, profiles []catalog.Profile, collection catalog.CollectionSeed) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// The collection and its fixtures are installed together, only when explicitly requested.
		result, err := tx.Exec(ctx, `
			INSERT INTO catalog_collections (slug, title, description) VALUES ($1, $2, $3)
			ON CONFLICT (slug) DO NOTHING`, featuredSlug, collection.Title, collection.Description)
		if err != nil || result.RowsAffected() == 0 {
			return err
		}
		for position, profile := range profiles {
			_, err := tx.Exec(ctx, `
				INSERT INTO catalog_creators (slug, name, description, about, languages, topics, platforms, cover, position)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (slug) DO NOTHING`,
				profile.Slug, profile.Name, profile.Description, profile.About,
				profile.Languages, profile.Topics, profile.Platforms, profile.Cover, position)
			if err != nil {
				return fmt.Errorf("seed creator %s: %w", profile.Slug, err)
			}
			if work := profile.Work; work != nil {
				_, err := tx.Exec(ctx, `
					INSERT INTO catalog_featured_works (creator_slug, title, format, summary, cover, paragraphs)
					VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (creator_slug) DO NOTHING`,
					profile.Slug, work.Title, work.Format, work.Summary, work.Cover, work.Paragraphs)
				if err != nil {
					return fmt.Errorf("seed work for %s: %w", profile.Slug, err)
				}
			}
		}
		for position, slug := range collection.CreatorSlugs {
			if _, err := tx.Exec(ctx, `
				INSERT INTO catalog_collection_members (collection_slug, creator_slug, position)
				VALUES ($1, $2, $3)`, featuredSlug, slug, position); err != nil {
				return fmt.Errorf("seed collection member %s: %w", slug, err)
			}
		}
		return nil
	})
}
