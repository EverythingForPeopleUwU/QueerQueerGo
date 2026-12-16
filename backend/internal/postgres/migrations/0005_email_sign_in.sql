-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

CREATE TABLE publication_email_codes (
    token_hash bytea PRIMARY KEY,
    address_hash bytea NOT NULL,
    client_hash bytea NOT NULL,
    code_mac bytea NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT now() + interval '10 minutes',
    failures integer NOT NULL DEFAULT 0 CHECK (failures BETWEEN 0 AND 5),
    consumed boolean NOT NULL DEFAULT false
);
CREATE INDEX publication_email_codes_issued_at ON publication_email_codes (issued_at);
CREATE INDEX publication_email_codes_address ON publication_email_codes (address_hash, issued_at);
CREATE INDEX publication_email_codes_client ON publication_email_codes (client_hash, issued_at);
