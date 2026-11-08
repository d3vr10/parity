#!/usr/bin/env bash
# Apply Atlas migrations for every pilot service database.
set -euo pipefail
backend="$(cd "$(dirname "$0")/.." && pwd)"

if ! command -v atlas >/dev/null 2>&1; then
  echo "atlas CLI not found; install from https://atlasgo.io" >&2
  exit 1
fi

apply_one() {
  local svc=$1
  local url=$2
  echo "==> $svc"
  (cd "$backend/services/$svc/db" && atlas migrate apply --env local --var "database_url=$url")
}

PG="${PARITY_PG_HOST:-127.0.0.1:5432}"

bash "$(dirname "$0")/ensure-presence-db.sh" 2>/dev/null || true

apply_one identity "postgres://identity:identity@${PG}/identity_db?sslmode=disable"
apply_one moderation "postgres://moderation:moderation@${PG}/moderation_db?sslmode=disable"
apply_one profiles "postgres://profiles:profiles@${PG}/profiles_db?sslmode=disable"
apply_one matching "postgres://matching:matching@${PG}/matching_db?sslmode=disable"
apply_one calls "postgres://calls:calls@${PG}/calls_db?sslmode=disable"

CHAT_DSN="postgres://chat:chat@${PG}/chat_db?sslmode=disable"

run_chat_backfill() {
  (cd "$backend/cmd/parityctl" && PARITY_CHAT_DATABASE_URL="$CHAT_DSN" go run . contacts backfill --sql --dsn "$CHAT_DSN")
}

# Expand (contacts columns) must be applied before backfill; finalize requires every thread has contact_id.
echo "==> chat (through contacts expand)"
set +e
(cd "$backend/services/chat/db" && atlas migrate apply --env local --var "database_url=$CHAT_DSN" --to-version 20251106120000)
expand_apply=$?
set -e
if [[ $expand_apply -ne 0 ]]; then
  echo "chat expand migration failed (see above)" >&2
  exit 1
fi

if run_chat_backfill; then
  :
else
  echo "parityctl contacts backfill failed" >&2
  exit 1
fi

apply_one chat "$CHAT_DSN"

apply_one presence "postgres://presence:presence@${PG}/presence_db?sslmode=disable"

echo "All migrations applied."
