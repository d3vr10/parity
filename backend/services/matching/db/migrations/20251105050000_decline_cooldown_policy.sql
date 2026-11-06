ALTER TABLE queue_entries
    ADD COLUMN IF NOT EXISTS decline_cooldown_seconds INT NOT NULL DEFAULT 30;
