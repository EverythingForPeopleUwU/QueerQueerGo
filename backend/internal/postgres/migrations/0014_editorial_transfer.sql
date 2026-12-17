-- SPDX-License-Identifier: AGPL-3.0-or-later
CREATE TABLE editorial_publication_previews (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_id text NOT NULL,
    intake_id uuid REFERENCES creator_intake(id) ON DELETE CASCADE,
    fields jsonb NOT NULL,
    expires_at timestamptz NOT NULL DEFAULT now()+interval '1 hour'
);

CREATE TABLE editorial_publication_transfers (
    intake_id uuid PRIMARY KEY REFERENCES editorial_publication_consent(intake_id) ON DELETE CASCADE,
    recipient_id uuid NOT NULL REFERENCES publication_accounts(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL
);

CREATE FUNCTION expire_hidden_editorial_consent() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE editorial_publication_consent SET remove_after=COALESCE(remove_after, now()+interval '30 days')
    WHERE creator_slug=NEW.slug;
    RETURN NEW;
END;
$$;

CREATE TRIGGER expire_hidden_editorial_consent
AFTER UPDATE OF visibility ON catalog_creators
FOR EACH ROW WHEN (NEW.visibility='hidden' AND OLD.visibility IS DISTINCT FROM NEW.visibility)
EXECUTE FUNCTION expire_hidden_editorial_consent();
