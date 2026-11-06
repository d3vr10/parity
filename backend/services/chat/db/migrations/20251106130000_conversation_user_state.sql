-- Per-user conversation preferences (Step B).

CREATE TABLE conversation_user_state (
    thread_id UUID NOT NULL REFERENCES chat_threads (id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    pinned BOOLEAN NOT NULL DEFAULT false,
    muted BOOLEAN NOT NULL DEFAULT false,
    archived BOOLEAN NOT NULL DEFAULT false,
    hidden BOOLEAN NOT NULL DEFAULT false,
    cleared_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (thread_id, user_id)
);

CREATE INDEX conversation_user_state_user_idx ON conversation_user_state (user_id);
