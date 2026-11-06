#!/usr/bin/env bash
# Create presence_db / presence role on an existing Postgres volume (init.sql only runs once).
set -euo pipefail
repo="$(cd "$(dirname "$0")/../.." && pwd)"
bash "$repo/deploy/compose/ensure-env.sh"
set -a
# shellcheck source=/dev/null
source "$repo/deploy/compose/.env"
set +a

host_port="${PARITY_PG_HOST:-127.0.0.1:5432}"
PGHOST="${host_port%%:*}"
PGPORT="${host_port##*:}"
if [[ "$PGHOST" == "$PGPORT" ]]; then
  PGPORT=5432
fi
PGUSER="${POSTGRES_USER:-parity}"
PGPASSWORD="${POSTGRES_PASSWORD:-parity}"

export PGPASSWORD
psql -h "$PGHOST" -p "$PGPORT" -U "$PGUSER" -d "${POSTGRES_DB:-parity}" -v ON_ERROR_STOP=1 \
  -f "$repo/deploy/compose/postgres/ensure-presence-db.sql"
echo "presence_db ready"
