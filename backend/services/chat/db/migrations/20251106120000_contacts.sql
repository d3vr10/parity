-- Contacts, mutual-like idempotency, one conversation per contact (greenfield).

CREATE TABLE contacts (
    id UUID PRIMARY KEY,
    user_low UUID NOT NULL,
    user_high UUID NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'removed')),
    source TEXT NOT NULL DEFAULT 'mutual_like'
        CHECK (source IN ('mutual_like', 'invite_link')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    removed_at TIMESTAMPTZ,
    removed_by UUID,
    CONSTRAINT contacts_users_ordered CHECK (user_low < user_high),
    CONSTRAINT contacts_users_distinct CHECK (user_low <> user_high)
);

CREATE UNIQUE INDEX contacts_active_pair_uidx ON contacts (user_low, user_high)
    WHERE status = 'active';

CREATE TABLE processed_events (
    call_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE chat_threads
    ADD COLUMN contact_id UUID NOT NULL REFERENCES contacts (id);

CREATE UNIQUE INDEX chat_threads_contact_id_uidx ON chat_threads (contact_id);