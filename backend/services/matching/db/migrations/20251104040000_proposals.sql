-- Week 6 proposals: accept card, decline cooldown, session pair blocks.

CREATE TABLE proposals (
    id UUID PRIMARY KEY,
    user_a UUID NOT NULL,
    user_b UUID NOT NULL,
    queue_session_a TEXT NOT NULL,
    queue_session_b TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    state TEXT NOT NULL DEFAULT 'pending',
    accept_a_at TIMESTAMPTZ,
    accept_b_at TIMESTAMPTZ,
    CONSTRAINT proposals_state_check CHECK (state IN ('pending', 'committed', 'declined', 'expired'))
);

CREATE INDEX proposals_pending_expires_idx ON proposals (expires_at) WHERE state = 'pending';

CREATE TABLE proposal_idempotency (
    proposal_id UUID NOT NULL,
    user_id UUID NOT NULL,
    action TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    result_state TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (proposal_id, user_id, action, idempotency_key)
);

CREATE TABLE queue_session_blocks (
    queue_session_id TEXT NOT NULL,
    blocked_user_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (queue_session_id, blocked_user_id)
);

ALTER TABLE queue_entries ADD COLUMN IF NOT EXISTS proposal_id UUID;
ALTER TABLE queue_entries ADD COLUMN IF NOT EXISTS decline_cooldown_until TIMESTAMPTZ;

-- Week 5 used "matched"; rename to committed for accept-card flow.
UPDATE queue_entries SET state = 'committed' WHERE state = 'matched';

ALTER TABLE queue_entries DROP CONSTRAINT IF EXISTS queue_entries_state_check;
ALTER TABLE queue_entries ADD CONSTRAINT queue_entries_state_check
    CHECK (state IN ('waiting', 'proposed', 'committed', 'left'));

DROP INDEX IF EXISTS queue_entries_waiting_idx;
CREATE INDEX queue_entries_waiting_idx ON queue_entries (state, coarse_area, joined_at)
    WHERE state = 'waiting';
