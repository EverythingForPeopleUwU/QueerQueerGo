-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

ALTER TABLE publication_sessions ADD COLUMN staff_auth boolean NOT NULL DEFAULT false;

CREATE TABLE publication_staff_credentials (
    email text PRIMARY KEY,
    account_id uuid NOT NULL UNIQUE REFERENCES publication_accounts(id) ON DELETE CASCADE,
    salt bytea,
    password_hash bytea,
    temporary_until timestamptz,
    CHECK ((salt IS NULL) = (password_hash IS NULL)),
    CHECK (password_hash IS NOT NULL OR temporary_until IS NOT NULL)
);
