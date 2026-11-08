CREATE TABLE user_preferences (
    user_id UUID PRIMARY KEY REFERENCES profiles(user_id) ON DELETE CASCADE,
    catalog_version INT NOT NULL DEFAULT 1,
    primary_intent TEXT NOT NULL DEFAULT 'intent_chitchat',
    secondary_intents TEXT[] NOT NULL DEFAULT '{}',
    topics TEXT[] NOT NULL DEFAULT '{}',
    match_with TEXT NOT NULL DEFAULT 'match_anyone',
    gender TEXT NOT NULL DEFAULT 'gender_unspecified',
    intent_changed_at TIMESTAMPTZ,
    match_with_changed_at TIMESTAMPTZ,
    needs_onboarding BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO user_preferences (
    user_id, catalog_version, primary_intent, secondary_intents, topics, match_with, gender,
    intent_changed_at, match_with_changed_at, needs_onboarding, updated_at
)
SELECT user_id, 1, 'intent_chitchat', '{}', '{}', 'match_anyone', 'gender_unspecified',
       NULL, NULL, false, now()
FROM profiles
ON CONFLICT (user_id) DO NOTHING;
