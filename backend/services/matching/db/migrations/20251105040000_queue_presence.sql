ALTER TABLE queue_entries
    ADD COLUMN IF NOT EXISTS last_active_at TIMESTAMPTZ NOT NULL DEFAULT now();

UPDATE queue_entries SET last_active_at = joined_at WHERE last_active_at < joined_at;
