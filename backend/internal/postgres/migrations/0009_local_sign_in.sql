-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

CREATE TABLE publication_local_passwords (
    account_id uuid PRIMARY KEY REFERENCES publication_account_usernames(account_id) ON DELETE CASCADE,
    salt bytea NOT NULL CHECK (octet_length(salt) = 16),
    password_hash bytea NOT NULL CHECK (octet_length(password_hash) = 32)
);
CREATE TABLE publication_recovery_codes (
    account_id uuid NOT NULL REFERENCES publication_local_passwords(account_id) ON DELETE CASCADE,
    code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
    PRIMARY KEY (account_id, code_hash)
);
CREATE TABLE publication_local_attempts (
    bucket bytea PRIMARY KEY,
    window_start timestamptz NOT NULL,
    attempts integer NOT NULL CHECK (attempts > 0)
);
CREATE INDEX publication_local_attempts_by_expiry ON publication_local_attempts (window_start);
ALTER TABLE publication_sessions
    ADD COLUMN local_auth boolean NOT NULL DEFAULT false,
    ADD COLUMN authenticated_at timestamptz;
