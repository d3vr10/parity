#!/usr/bin/env bash
set -euo pipefail
backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"
keys="$repo/deploy/compose/service-keys"
export PARITY_SERVICE_REGISTRY="$keys/registry.yaml"
export PARITY_GRPC_ALLOWLIST="$keys/allowlist.yaml"

run_identity() {
  export PARITY_SERVICE_NAME=identity
  export PARITY_GRPC_ADDR=127.0.0.1:50052
  export PARITY_HTTP_ADDR=127.0.0.1:8082
  export PARITY_SERVICE_PRIVATE_KEY="$keys/identity.key.pem"
  export PARITY_USER_JWT_PRIVATE_KEY="$keys/identity.key.pem"
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://identity:identity@127.0.0.1:5432/identity_db?sslmode=disable}"
  export PARITY_WEBAUTHN_RP_ID="${PARITY_WEBAUTHN_RP_ID:-localhost}"
  export PARITY_WEBAUTHN_ORIGIN="${PARITY_WEBAUTHN_ORIGIN:-http://localhost:5173}"
  cd "$backend/services/identity"
  exec go run ./cmd/identity
}

case "${1:-}" in
  identity) run_identity ;;
  *)
    echo "usage: $0 identity"
    echo "For calls/gateway use scripts/run-week2.sh"
    exit 1
    ;;
esac
