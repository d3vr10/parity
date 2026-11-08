-- Invite-link contacts + nullable call_id for invite-originated threads.

ALTER TABLE contacts
    ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'mutual_like'
        CHECK (source IN ('mutual_like', 'invite_link'));

ALTER TABLE chat_threads
    ALTER COLUMN call_id DROP NOT NULL;

ALTER TABLE chat_threads DROP CONSTRAINT IF EXISTS chat_threads_call_id_key;
DROP INDEX IF EXISTS chat_threads_call_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS chat_threads_call_id_uidx ON chat_threads (call_id)
    WHERE call_id IS NOT NULL;

CREATE TABLE contact_invites (
    id UUID PRIMARY KEY,
    token_hash BYTEA NOT NULL UNIQUE,
    inviter_id UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    max_uses INT NOT NULL CHECK (max_uses > 0),
    uses INT NOT NULL DEFAULT 0 CHECK (uses >= 0),
    revoked_at TIMESTAMPTZ,
    display_name_override TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT contact_invites_uses_cap CHECK (uses <= max_uses)
);

CREATE INDEX contact_invites_inviter_idx ON contact_invites (inviter_id);

CREATE TABLE invite_signup_quota (
    inviter_id UUID NOT NULL,
    month_key TEXT NOT NULL,
    signup_count INT NOT NULL DEFAULT 0 CHECK (signup_count >= 0),
    PRIMARY KEY (inviter_id, month_key)
);

CREATE TABLE invite_signup_pending (
    pending_user_id UUID PRIMARY KEY,
    invite_id UUID NOT NULL REFERENCES contact_invites (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
