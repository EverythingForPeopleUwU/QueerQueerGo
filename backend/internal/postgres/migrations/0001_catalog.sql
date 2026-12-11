-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

CREATE TABLE catalog_creators (
    slug text PRIMARY KEY CHECK (slug <> ''),
    name text NOT NULL CHECK (name <> ''),
    description text NOT NULL,
    about text NOT NULL DEFAULT '',
    languages text[] NOT NULL DEFAULT '{}',
    topics text[] NOT NULL DEFAULT '{}',
    platforms text[] NOT NULL DEFAULT '{}',
    cover text NOT NULL,
    position integer NOT NULL DEFAULT 0 CHECK (position >= 0)
);

CREATE TABLE catalog_featured_works (
    creator_slug text PRIMARY KEY REFERENCES catalog_creators(slug) ON DELETE CASCADE,
    title text NOT NULL,
    format text NOT NULL,
    summary text NOT NULL,
    cover text NOT NULL,
    paragraphs text[] NOT NULL
);

CREATE TABLE catalog_collections (
    slug text PRIMARY KEY,
    title text NOT NULL,
    description text NOT NULL
);

CREATE TABLE catalog_collection_members (
    collection_slug text NOT NULL REFERENCES catalog_collections(slug) ON DELETE CASCADE,
    creator_slug text NOT NULL REFERENCES catalog_creators(slug) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY (collection_slug, creator_slug),
    UNIQUE (collection_slug, position)
);

CREATE FUNCTION catalog_fold(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    RETURN replace(lower(btrim(value) COLLATE pg_catalog.pg_c_utf8), 'ё', 'е');
