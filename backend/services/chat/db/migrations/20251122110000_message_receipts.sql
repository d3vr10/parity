-- Per-message delivery/read for the recipient (1:1 threads).

ALTER TABLE chat_messages
    ADD COLUMN delivered_at TIMESTAMPTZ,
    ADD COLUMN read_at TIMESTAMPTZ;

CREATE INDEX chat_messages_thread_undelivered_idx
    ON chat_messages (thread_id)
    WHERE delivered_at IS NULL;

CREATE INDEX chat_messages_thread_unread_idx
    ON chat_messages (thread_id)
    WHERE read_at IS NULL;
