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
set +e
apply_one chat "$CHAT_DSN"
chat_apply=$?
set -e
if [[ $chat_apply -ne 0 ]]; then
  echo "==> chat (retry after backfill)"
  go run "$backend/services/chat/cmd/backfill-contacts" -dsn "$CHAT_DSN"
  apply_one chat "$CHAT_DSN"
else
  go run "$backend/services/chat/cmd/backfill-contacts" -dsn "$CHAT_DSN" || true
fi

apply_one presence "postgres://presence:presence@${PG}/presence_db?sslmode=disable"

echo "All migrations applied."
