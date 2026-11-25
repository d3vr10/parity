-- Single call level: want and offer always match the lower preset.
UPDATE profiles
SET
    want_preset = LEAST(want_preset, offer_preset),
    offer_preset = LEAST(want_preset, offer_preset);

ALTER TABLE user_preferences
    ADD COLUMN IF NOT EXISTS topics_love TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS topics_into TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS languages TEXT[] NOT NULL DEFAULT '{en}';

UPDATE user_preferences
SET topics_into = topics
WHERE cardinality(topics) > 0 AND cardinality(topics_into) = 0 AND cardinality(topics_love) = 0;

ALTER TABLE user_preferences
    ALTER COLUMN primary_intent SET DEFAULT 'intent_open';

UPDATE user_preferences
SET primary_intent = 'intent_open'
WHERE primary_intent = 'intent_chitchat'
  AND cardinality(secondary_intents) = 0
  AND cardinality(topics) = 0
  AND cardinality(topics_love) = 0
  AND cardinality(topics_into) = 0;

UPDATE user_preferences SET catalog_version = 2 WHERE catalog_version < 2;