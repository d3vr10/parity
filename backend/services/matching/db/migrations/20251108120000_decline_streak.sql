-- Escalating cooldown for repeated explicit declines (passes).
ALTER TABLE queue_entries
    ADD COLUMN IF NOT EXISTS decline_streak INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS last_decline_at TIMESTAMPTZ;
