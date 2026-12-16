-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.


CREATE TABLE editorial_publication_consent (
    intake_id uuid PRIMARY KEY REFERENCES creator_intake(id),
    creator_slug text NOT NULL,
    revision integer NOT NULL,
    image bytea,
    remove_after timestamptz,
    UNIQUE (creator_slug, revision),
    FOREIGN KEY (creator_slug, revision)
        REFERENCES catalog_profile_revisions(creator_slug, revision) ON DELETE CASCADE
);
