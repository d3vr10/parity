-- Week 7 call lifecycle, like window, resume tokens.

CREATE TABLE calls (
    id UUID PRIMARY KEY,
    proposal_id UUID,
    user_a UUID NOT NULL,
    user_b UUID NOT NULL,
    room_id TEXT NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    connected_at TIMESTAMPTZ,
    ended_at TIMESTAMPTZ,
    like_window_ends_at TIMESTAMPTZ,
    CONSTRAINT calls_state_check CHECK (state IN ('pending', 'active', 'ended', 'closed'))
);

CREATE UNIQUE INDEX calls_users_open_idx ON calls (user_a, user_b)
    WHERE state IN ('pending', 'active', 'ended');

CREATE TABLE call_participants (
    call_id UUID NOT NULL REFERENCES calls (id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    peer_id TEXT NOT NULL,
    PRIMARY KEY (call_id, user_id)
);

CREATE TABLE call_decisions (
    call_id UUID NOT NULL REFERENCES calls (id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    decision TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (call_id, user_id),
    CONSTRAINT call_decisions_decision_check CHECK (decision IN ('like', 'pass'))
);

CREATE TABLE call_idempotency (
    idempotency_key TEXT PRIMARY KEY,
    call_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE resume_tokens (
    id UUID PRIMARY KEY,
    call_id UUID NOT NULL REFERENCES calls (id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    token_hash BYTEA NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX resume_tokens_expires_idx ON resume_tokens (expires_at) WHERE used_at IS NULL;
