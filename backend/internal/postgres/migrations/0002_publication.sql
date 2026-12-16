-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

ALTER TABLE catalog_creators
    ADD COLUMN owner_id text,
    ADD COLUMN visibility text NOT NULL DEFAULT 'published'
        CHECK (visibility IN ('unpublished', 'published', 'hidden')),
    ADD COLUMN published_revision integer;

CREATE TABLE catalog_profile_revisions (
    creator_slug text NOT NULL REFERENCES catalog_creators(slug) ON DELETE CASCADE,
    revision integer NOT NULL CHECK (revision > 0),
    fields jsonb NOT NULL,
    state text NOT NULL CHECK (state IN ('draft', 'submitted', 'approved', 'changes_requested', 'rejected', 'withdrawn')),
    consent_at timestamptz,
    decided_at timestamptz,
    decided_by text NOT NULL DEFAULT '',
    reason text NOT NULL DEFAULT '',
    PRIMARY KEY (creator_slug, revision),
    CHECK (state = 'draft' OR consent_at IS NOT NULL),
    CHECK (state NOT IN ('approved', 'changes_requested', 'rejected') OR decided_at IS NOT NULL)
);

ALTER TABLE catalog_creators ADD CONSTRAINT catalog_published_revision_fk
    FOREIGN KEY (slug, published_revision) REFERENCES catalog_profile_revisions (creator_slug, revision);
