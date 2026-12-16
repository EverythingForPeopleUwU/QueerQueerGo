-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

CREATE TABLE publication_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    issuer text NOT NULL,
    subject text NOT NULL,
    role text NOT NULL CHECK (role IN ('member', 'author', 'editor', 'disabled')),
    UNIQUE (issuer, subject)
);

CREATE TABLE publication_login_attempts (
    token_hash bytea PRIMARY KEY,
    state text NOT NULL,
    nonce text NOT NULL,
    verifier text NOT NULL,
    expires_at timestamptz NOT NULL
);

CREATE TABLE publication_sessions (
    token_hash bytea PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES publication_accounts(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('member', 'author', 'editor')),
    expires_at timestamptz NOT NULL
);
CREATE INDEX publication_sessions_by_account ON publication_sessions (account_id);
CREATE INDEX publication_sessions_by_expiry ON publication_sessions (expires_at);
CREATE INDEX publication_login_attempts_by_expiry ON publication_login_attempts (expires_at);

ALTER TABLE catalog_profile_revisions ADD COLUMN platform_verified boolean NOT NULL DEFAULT false;
ALTER TABLE catalog_creators ADD COLUMN public_link text NOT NULL DEFAULT '';
