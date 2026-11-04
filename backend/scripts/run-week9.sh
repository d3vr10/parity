#!/usr/bin/env bash
# Week 9: pilot client complete (queue → accept → call → like → chat) + safety APIs.
# Exit test: full path in two browsers on http://localhost:5173 (same coarse area).
set -euo pipefail
backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"

echo "Week 9 uses the Week 8 backend stack plus gateway moderation for /v1/safety/*."
echo "Start: make dev-backend && make frontend-dev"
echo "Migrate: bash $backend/scripts/migrate-all.sh"
echo ""
exec bash "$backend/scripts/run-week8.sh" "${1:-}"
