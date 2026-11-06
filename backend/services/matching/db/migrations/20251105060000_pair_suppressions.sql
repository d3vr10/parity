-- ADR-0023: pair-keyed proposal suppression (replaces queue_session_blocks).

DROP TABLE IF EXISTS queue_session_blocks;

CREATE TABLE pair_suppressions (
    user_low UUID NOT NULL,
    user_high UUID NOT NULL,
    until_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_low, user_high),
    CONSTRAINT pair_suppressions_order_check CHECK (user_low < user_high)
);

CREATE INDEX pair_suppressions_until_idx ON pair_suppressions (until_at);
