-- Pairs with an active chat contact must not be proposed (event-synced from chat).

CREATE TABLE active_contact_blocks (
    user_low UUID NOT NULL,
    user_high UUID NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_low, user_high),
    CONSTRAINT active_contact_blocks_order_check CHECK (user_low < user_high)
);