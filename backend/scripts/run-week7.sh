#!/usr/bin/env bash
# Week 7: calls lifecycle (Postgres), like window, resume tokens.
# Gateway resume: /ws?ticket=...&resume=TOKEN
set -euo pipefail
backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"
keys="$repo/deploy/compose/service-keys"
export PARITY_SERVICE_REGISTRY="$keys/registry.yaml"
export PARITY_GRPC_ALLOWLIST="$keys/allowlist.yaml"
export PARITY_TURN_SECRET=parity-dev-secret
export PARITY_TURN_URLS="stun:127.0.0.1:3478,turn:127.0.0.1:3478?transport=udp"

run_calls() {
  export PARITY_SERVICE_NAME=calls
  export PARITY_GRPC_ADDR=127.0.0.1:50053
  export PARITY_HTTP_ADDR=127.0.0.1:8083
  export PARITY_SERVICE_PRIVATE_KEY="$keys/calls.key.pem"
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://calls:calls@127.0.0.1:5432/calls_db?sslmode=disable}"
  cd "$backend/services/calls"
  exec go run ./cmd/calls
}

run_gateway() {
  export PARITY_SERVICE_NAME=gateway
  export PARITY_HTTP_ADDR=127.0.0.1:8081
  export PARITY_CALLS_GRPC_ADDR=127.0.0.1:50053
  export PARITY_IDENTITY_GRPC_ADDR=127.0.0.1:50052
  export PARITY_SERVICE_PRIVATE_KEY="$keys/gateway.key.pem"
  cd "$backend/services/gateway"
  exec go run ./cmd/gateway
}

case "${1:-}" in
  calls) run_calls ;;
  gateway) run_gateway ;;
  *)
    echo "usage: $0 {calls|gateway}"
    echo "Apply calls DB migrations first: atlas migrate apply --dir file://migrations --url \"\$PARITY_DATABASE_URL\""
    exit 1
    ;;
esac
