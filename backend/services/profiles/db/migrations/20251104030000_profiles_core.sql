CREATE TABLE profiles (
    user_id UUID PRIMARY KEY,
    want_preset SMALLINT NOT NULL DEFAULT 1,
    offer_preset SMALLINT NOT NULL DEFAULT 1,
    coarse_area TEXT NOT NULL DEFAULT 'default',
    relaxation_enabled BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
