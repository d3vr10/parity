-- Credentials created before this column are Bitwarden passkeys, which set backup-eligible.
ALTER TABLE passkeys ADD COLUMN backup_eligible BOOLEAN NOT NULL DEFAULT false;
UPDATE passkeys SET backup_eligible = true;
