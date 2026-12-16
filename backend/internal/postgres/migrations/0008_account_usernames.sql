-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

-- Local credentials can be added to existing accounts without changing their IDs.
CREATE TABLE publication_account_usernames (
    account_id uuid PRIMARY KEY REFERENCES publication_accounts(id) ON DELETE CASCADE,
    username text COLLATE "C" NOT NULL UNIQUE
        CHECK (username ~ '^[a-z0-9][a-z0-9._-]{2,31}$')
);
