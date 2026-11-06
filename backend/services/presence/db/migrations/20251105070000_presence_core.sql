CREATE TABLE presence_settings (
    user_id UUID PRIMARY KEY,
    show_online BOOLEAN NOT NULL DEFAULT FALSE,
    show_last_seen BOOLEAN NOT NULL DEFAULT FALSE,
    share_typing BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE presence_last_seen (
    user_id UUID PRIMARY KEY,
    seen_at_hour TIMESTAMPTZ NOT NULL
);
