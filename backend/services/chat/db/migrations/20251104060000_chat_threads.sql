-- Week 8: chat threads after mutual like.

CREATE TABLE chat_threads (
    id UUID PRIMARY KEY,
    call_id UUID NOT NULL UNIQUE,
    user_a UUID NOT NULL,
    user_b UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chat_threads_users_distinct CHECK (user_a <> user_b)
);

CREATE INDEX chat_threads_user_a_idx ON chat_threads (user_a);
CREATE INDEX chat_threads_user_b_idx ON chat_threads (user_b);

CREATE TABLE chat_messages (
    id UUID PRIMARY KEY,
    thread_id UUID NOT NULL REFERENCES chat_threads (id) ON DELETE CASCADE,
    sender_user_id UUID NOT NULL,
    body TEXT NOT NULL,
    idempotency_key TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX chat_messages_thread_created_idx ON chat_messages (thread_id, created_at);
