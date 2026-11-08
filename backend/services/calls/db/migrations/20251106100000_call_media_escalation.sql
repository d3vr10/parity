-- In-call media levels and escalation proposals.

CREATE TABLE call_media_state (
    call_id UUID PRIMARY KEY REFERENCES calls (id) ON DELETE CASCADE,
    a_send SMALLINT NOT NULL DEFAULT 1,
    a_recv SMALLINT NOT NULL DEFAULT 1,
    b_send SMALLINT NOT NULL DEFAULT 1,
    b_recv SMALLINT NOT NULL DEFAULT 1,
    version INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT call_media_state_levels_check CHECK (
        a_send BETWEEN 1 AND 3 AND a_recv BETWEEN 1 AND 3
        AND b_send BETWEEN 1 AND 3 AND b_recv BETWEEN 1 AND 3
    )
);

CREATE TABLE call_escalations (
    id UUID PRIMARY KEY,
    call_id UUID NOT NULL REFERENCES calls (id) ON DELETE CASCADE,
    proposer_id UUID NOT NULL,
    kind TEXT NOT NULL,
    level SMALLINT NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ,
    CONSTRAINT call_escalations_kind_check CHECK (kind IN ('offer', 'request', 'both')),
    CONSTRAINT call_escalations_state_check CHECK (state IN ('pending', 'accepted', 'declined', 'expired', 'cancelled')),
    CONSTRAINT call_escalations_level_check CHECK (level BETWEEN 2 AND 3)
);

CREATE INDEX call_escalations_call_pending_idx ON call_escalations (call_id) WHERE state = 'pending';
