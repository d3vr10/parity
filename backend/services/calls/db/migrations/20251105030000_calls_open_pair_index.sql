-- Ended calls (like window) must not block a new match between the same pair.
DROP INDEX IF EXISTS calls_users_open_idx;

CREATE UNIQUE INDEX calls_users_open_idx ON calls (user_a, user_b)
    WHERE state IN ('pending', 'active');
