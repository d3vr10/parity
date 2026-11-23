-- Default display_name to username when unset (chat/contact labels).
UPDATE profiles
SET display_name = username
WHERE username IS NOT NULL
  AND trim(username) <> ''
  AND (display_name IS NULL OR trim(display_name) = '');