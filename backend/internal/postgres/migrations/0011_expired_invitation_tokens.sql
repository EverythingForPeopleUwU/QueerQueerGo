-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.


ALTER TABLE creator_intake DROP CONSTRAINT creator_intake_check;
ALTER TABLE creator_intake ADD CONSTRAINT creator_intake_token_state CHECK (
    (token_hash IS NULL) = (expires_at IS NULL)
    AND (state <> 'invited' OR token_hash IS NOT NULL)
    AND (state IN ('invited', 'claimed') OR token_hash IS NULL)
);
