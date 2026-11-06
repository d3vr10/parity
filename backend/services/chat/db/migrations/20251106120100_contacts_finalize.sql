-- Enforce one conversation per contact after backfill-contacts has run.

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM chat_threads WHERE contact_id IS NULL) THEN
        RAISE EXCEPTION 'chat_threads.contact_id is NULL: run backfill-contacts before this migration';
    END IF;
END $$;

ALTER TABLE chat_threads
    ALTER COLUMN contact_id SET NOT NULL;

CREATE UNIQUE INDEX contacts_active_pair_uidx ON contacts (user_low, user_high)
    WHERE status = 'active';
