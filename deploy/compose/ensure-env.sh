#!/usr/bin/env bash
# Ensure deploy/compose/.env exists and contains every key from .env.example (without overwriting secrets).
set -euo pipefail
dir="$(cd "$(dirname "$0")" && pwd)"
example="$dir/.env.example"
envfile="$dir/.env"

if [[ ! -f "$example" ]]; then
  echo "missing $example" >&2
  exit 1
fi

if [[ ! -f "$envfile" ]]; then
  cp "$example" "$envfile"
  echo "created $envfile from .env.example"
  exit 0
fi

added=0
while IFS= read -r line || [[ -n "$line" ]]; do
  [[ "$line" =~ ^[[:space:]]*# ]] && continue
  [[ "$line" =~ ^[[:space:]]*$ ]] && continue
  key="${line%%=*}"
  key="${key%%[[:space:]]*}"
  [[ -z "$key" ]] && continue
  if ! grep -qE "^${key}=" "$envfile" 2>/dev/null; then
    printf '%s\n' "$line" >>"$envfile"
    added=$((added + 1))
  fi
done <"$example"

if [[ "$added" -gt 0 ]]; then
  echo "added $added missing key(s) to $envfile from .env.example"
fi
