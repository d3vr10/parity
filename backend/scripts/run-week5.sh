#!/usr/bin/env bash
set -euo pipefail
backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"
keys="$repo/deploy/compose/service-keys"
export PARITY_SERVICE_REGISTRY="$keys/registry.yaml"
export PARITY_GRPC_ALLOWLIST="$keys/allowlist.yaml"

run_profiles() {
  export PARITY_SERVICE_NAME=profiles
  export PARITY_GRPC_ADDR=127.0.0.1:50055
  export PARITY_HTTP_ADDR=127.0.0.1:8085
  export PARITY_SERVICE_PRIVATE_KEY="$keys/profiles.key.pem"
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://profiles:profiles@127.0.0.1:5432/profiles_db?sslmode=disable}"
  cd "$backend/services/profiles"
  exec go run ./cmd/profiles
}

run_matching() {
  export PARITY_SERVICE_NAME=matching
  export PARITY_GRPC_ADDR=127.0.0.1:50051
  export PARITY_HTTP_ADDR=127.0.0.1:8086
  export PARITY_SERVICE_PRIVATE_KEY="$keys/matching.key.pem"
  export PARITY_MODERATION_GRPC_ADDR=127.0.0.1:50054
  export PARITY_PROFILES_GRPC_ADDR=127.0.0.1:50055
  export PARITY_IDENTITY_GRPC_ADDR=127.0.0.1:50052
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://matching:matching@127.0.0.1:5432/matching_db?sslmode=disable}"
  export VALKEY_ADDR="${VALKEY_ADDR:-127.0.0.1:6379}"
  export VALKEY_USERNAME="${VALKEY_USERNAME:-presence}"
  export VALKEY_PRESENCE_PASSWORD="${VALKEY_PRESENCE_PASSWORD:-}"
  cd "$backend/services/matching"
  exec go run ./cmd/matching
}

case "${1:-}" in
  profiles) run_profiles ;;
  matching) run_matching ;;
  *)
    echo "usage: $0 {profiles|matching}"
    echo "Requires postgres, identity, moderation; apply Atlas migrations first."
    exit 1
    ;;
esac
