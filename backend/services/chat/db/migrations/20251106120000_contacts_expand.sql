-- Contacts + idempotent mutual-like processing (expand; backfill before finalize).

CREATE TABLE contacts (
    id UUID PRIMARY KEY,
    user_low UUID NOT NULL,
    user_high UUID NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'removed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    removed_at TIMESTAMPTZ,
    removed_by UUID,
    CONSTRAINT contacts_users_ordered CHECK (user_low < user_high),
    CONSTRAINT contacts_users_distinct CHECK (user_low <> user_high)
);

CREATE TABLE processed_events (
    call_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE chat_threads
    ADD COLUMN contact_id UUID REFERENCES contacts (id);

CREATE UNIQUE INDEX chat_threads_contact_id_uidx ON chat_threads (contact_id)
    WHERE contact_id IS NOT NULL;

CREATE TABLE chat_schema_jobs (
    job_name TEXT PRIMARY KEY,
    completed_at TIMESTAMPTZ NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb
);
