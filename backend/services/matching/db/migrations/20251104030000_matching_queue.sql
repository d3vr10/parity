CREATE TABLE queue_entries (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE,
    queue_session_id TEXT NOT NULL,
    coarse_area TEXT NOT NULL,
    want_preset SMALLINT NOT NULL,
    offer_preset SMALLINT NOT NULL,
    relaxation_enabled BOOLEAN NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    state TEXT NOT NULL DEFAULT 'waiting',
    partner_user_id UUID,
    matched_at TIMESTAMPTZ,
    CONSTRAINT queue_entries_state_check CHECK (state IN ('waiting', 'matched', 'left'))
);

CREATE INDEX queue_entries_waiting_idx ON queue_entries (state, coarse_area, joined_at)
    WHERE state = 'waiting';
