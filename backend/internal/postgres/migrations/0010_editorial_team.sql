-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Copyright (c) 2026 Arina, for original material owned by Arina.
-- Made by Arina with love <3
-- Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

ALTER TABLE publication_accounts
    ADD COLUMN is_founder boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT publication_founder_is_editor CHECK (NOT is_founder OR role = 'editor');

CREATE UNIQUE INDEX publication_single_founder ON publication_accounts (is_founder) WHERE is_founder;

CREATE FUNCTION protect_publication_founder() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'the founder account cannot be deleted';
    END IF;
    IF ROW(NEW.id, NEW.issuer, NEW.subject, NEW.role, NEW.is_founder)
        IS DISTINCT FROM ROW(OLD.id, OLD.issuer, OLD.subject, OLD.role, OLD.is_founder) THEN
        RAISE EXCEPTION 'the founder identity and access cannot be changed';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER publication_founder_guard
    BEFORE UPDATE OR DELETE ON publication_accounts
    FOR EACH ROW WHEN (OLD.is_founder)
    EXECUTE FUNCTION protect_publication_founder();

ALTER TABLE publication_login_attempts ADD COLUMN editor_only boolean NOT NULL DEFAULT false;

CREATE TABLE publication_editor_invitations (
    account_id uuid PRIMARY KEY REFERENCES publication_accounts(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    previous_role text CHECK (previous_role IN ('member', 'author'))
);
