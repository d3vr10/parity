CREATE TABLE IF NOT EXISTS profile_avatars (
    user_id UUID PRIMARY KEY,
    object_key TEXT NOT NULL,
    version BIGINT NOT NULL,
    byte_size INT NOT NULL,
    sha256 TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS avatar_change_events (
    user_id UUID NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS avatar_change_events_user_at_idx
    ON avatar_change_events (user_id, changed_at DESC);

CREATE TABLE IF NOT EXISTS privacy_settings (
    user_id UUID PRIMARY KEY,
    show_avatar BOOLEAN NOT NULL DEFAULT true,
    show_last_seen BOOLEAN NOT NULL DEFAULT true,
    show_online BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS privacy_hides (
    owner_user_id UUID NOT NULL,
    target_user_id UUID NOT NULL,
    hide_avatar BOOLEAN NOT NULL DEFAULT false,
    hide_last_seen BOOLEAN NOT NULL DEFAULT false,
    hide_online BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (owner_user_id, target_user_id)
);
CREATE INDEX IF NOT EXISTS privacy_hides_target_idx ON privacy_hides (target_user_id);
