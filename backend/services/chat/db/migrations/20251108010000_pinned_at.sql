-- Pin order: older pins stay above; newly pinned append below.
ALTER TABLE conversation_user_state
    ADD COLUMN pinned_at TIMESTAMPTZ;

UPDATE conversation_user_state
SET pinned_at = updated_at
WHERE pinned AND pinned_at IS NULL;
