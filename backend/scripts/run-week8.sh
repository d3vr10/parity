#!/usr/bin/env bash
# Week 8: chat threads after mutual like; calls outbox → chat; gateway /v1/chat/*.
set -euo pipefail
backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"
keys="$repo/deploy/compose/service-keys"
export PARITY_SERVICE_REGISTRY="$keys/registry.yaml"
export PARITY_GRPC_ALLOWLIST="$keys/allowlist.yaml"

run_chat() {
  export PARITY_MODERATION_GRPC_ADDR=127.0.0.1:50054
  export PARITY_SERVICE_NAME=chat
  export PARITY_GRPC_ADDR=127.0.0.1:50056
  export PARITY_HTTP_ADDR=127.0.0.1:8087
  export PARITY_SERVICE_PRIVATE_KEY="$keys/chat.key.pem"
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://chat:chat@127.0.0.1:5432/chat_db?sslmode=disable}"
  cd "$backend/services/chat"
  exec go run ./cmd/chat
}

run_calls() {
  export PARITY_SERVICE_NAME=calls
  export PARITY_GRPC_ADDR=127.0.0.1:50053
  export PARITY_HTTP_ADDR=127.0.0.1:8083
  export PARITY_SERVICE_PRIVATE_KEY="$keys/calls.key.pem"
  export PARITY_CHAT_GRPC_ADDR=127.0.0.1:50056
  export PARITY_DATABASE_URL="${PARITY_DATABASE_URL:-postgres://calls:calls@127.0.0.1:5432/calls_db?sslmode=disable}"
  cd "$backend/services/calls"
  exec go run ./cmd/calls
}

run_gateway() {
  export PARITY_SERVICE_NAME=gateway
  export PARITY_HTTP_ADDR=127.0.0.1:8081
  export PARITY_CALLS_GRPC_ADDR=127.0.0.1:50053
  export PARITY_IDENTITY_GRPC_ADDR=127.0.0.1:50052
  export PARITY_CHAT_GRPC_ADDR=127.0.0.1:50056
  export PARITY_MODERATION_GRPC_ADDR=127.0.0.1:50054
  export PARITY_SERVICE_PRIVATE_KEY="$keys/gateway.key.pem"
  export PARITY_TELEMETRY_JWT_SECRET="${PARITY_TELEMETRY_JWT_SECRET:-parity-dev-telemetry-secret}"
  cd "$backend/services/gateway"
  exec go run ./cmd/gateway
}

case "${1:-}" in
  chat) run_chat ;;
  calls) run_calls ;;
  gateway) run_gateway ;;
  *)
    echo "usage: $0 {chat|calls|gateway}"
    echo "Apply chat DB migration: atlas migrate apply --dir file://db/migrations --url \"\$PARITY_DATABASE_URL\""
    exit 1
    ;;
esac
