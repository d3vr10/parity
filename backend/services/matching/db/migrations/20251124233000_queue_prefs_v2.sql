ALTER TABLE queue_entries
    ADD COLUMN IF NOT EXISTS topics_love TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS topics_into TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS languages TEXT[] NOT NULL DEFAULT '{en}';

UPDATE queue_entries
SET topics_into = topics
WHERE cardinality(topics) > 0
  AND cardinality(topics_into) = 0
  AND cardinality(topics_love) = 0;