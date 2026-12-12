-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

CREATE TABLE creator_intake (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    origin text NOT NULL CHECK (origin IN ('community', 'editor')),
    state text NOT NULL CHECK (state IN ('suggested', 'invited', 'claimed', 'declined', 'closed')),
    fields jsonb NOT NULL,
    link_key text NOT NULL,
    submitted_by text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    token_hash bytea UNIQUE,
    expires_at timestamptz,
    claimed_by text,
    profile_slug text REFERENCES catalog_creators(slug),
    CHECK ((state IN ('invited', 'claimed')) = (token_hash IS NOT NULL AND expires_at IS NOT NULL)),
    CHECK ((state = 'claimed') = (profile_slug IS NOT NULL AND claimed_by IS NOT NULL))
);

CREATE UNIQUE INDEX creator_intake_active_link ON creator_intake (link_key)
    WHERE state IN ('suggested', 'invited');
CREATE INDEX creator_intake_by_submitter ON creator_intake (submitted_by, created_at)
    WHERE origin = 'community';
CREATE INDEX creator_intake_by_state ON creator_intake (state, created_at, id);
