-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

ALTER TABLE creator_intake ADD COLUMN recipient_id uuid;
CREATE INDEX creator_intake_by_profile ON creator_intake (profile_slug) WHERE profile_slug IS NOT NULL;
