ALTER TABLE queue_entries
    ADD COLUMN IF NOT EXISTS accept_miss_streak INT NOT NULL DEFAULT 0;
