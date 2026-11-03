#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
keys="$root/deploy/compose/service-keys"
export PARITY_SERVICE_REGISTRY="$keys/registry.yaml"
export PARITY_GRPC_ALLOWLIST="$keys/allowlist.yaml"

run_moderation() {
  export PARITY_SERVICE_NAME=moderation
  export PARITY_GRPC_ADDR=127.0.0.1:50054
  export PARITY_HTTP_ADDR=127.0.0.1:8084
  export PARITY_SERVICE_PRIVATE_KEY="$keys/moderation.key.pem"
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://moderation:moderation@127.0.0.1:5432/moderation_db?sslmode=disable}"
  cd "$root/services/moderation"
  exec go run ./cmd/moderation
}

case "${1:-}" in
  moderation) run_moderation ;;
  *)
    echo "usage: $0 moderation"
    exit 1
    ;;
esac
