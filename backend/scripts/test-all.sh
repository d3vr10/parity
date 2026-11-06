#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root/proto"
buf lint
buf generate
for mod in gen/go pkg/expression pkg/service services/bff services/calls services/chat services/gateway services/identity services/matching services/moderation services/presence services/profiles; do
  (cd "$root/$mod" && go test ./...)
done
