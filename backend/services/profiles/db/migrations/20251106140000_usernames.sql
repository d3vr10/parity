-- Usernames and basic social profile (expand only).

ALTER TABLE profiles
    ADD COLUMN username TEXT,
    ADD COLUMN display_name TEXT,
    ADD COLUMN bio TEXT,
    ADD COLUMN username_changed_at TIMESTAMPTZ;

CREATE UNIQUE INDEX profiles_username_uidx ON profiles (username)
    WHERE username IS NOT NULL;

CREATE TABLE username_reservations (
    username TEXT PRIMARY KEY,
    user_id UUID NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX username_reservations_user_idx ON username_reservations (user_id);
