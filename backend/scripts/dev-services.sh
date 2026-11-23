#!/usr/bin/env bash
# Start/stop local backend for the Week 9 pilot client (identity … chat, gateway).
# Each run-week*.sh uses exec and blocks — use this script instead of one terminal per service.
set -euo pipefail

backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"
state_dir="$repo/.dev"
pid_dir="$state_dir/pids"
log_dir="$state_dir/logs"

mkdir -p "$pid_dir" "$log_dir"

compose_env="$repo/deploy/compose/.env"
if [[ -f "$compose_env" ]]; then
  set -a
  # shellcheck source=/dev/null
  source "$compose_env"
  set +a
fi

# go run leaves the compiled binary listening after the wrapper exits; free these on stop/start.
declare -A SERVICE_PORT=(
  [gateway]=8081
  [identity]=8082
  [calls]=8083
  [moderation]=8084
  [profiles]=8085
  [matching]=8086
  [chat]=8087
  [presence]=8088
)

port_in_use() {
  local port=$1
  ss -tln 2>/dev/null | grep -q ":${port} "
}

wait_for_port() {
  local port=$1
  local attempts=${2:-120}
  local i
  for ((i = 1; i <= attempts; i++)); do
    if port_in_use "$port"; then
      return 0
    fi
    sleep 0.25
  done
  return 1
}

free_port() {
  local port=$1
  if port_in_use "$port"; then
    echo "releasing port ${port}..." >&2
    if command -v fuser >/dev/null 2>&1; then
      fuser -k "${port}/tcp" 2>/dev/null || true
    else
      echo "warning: fuser not found; kill the process on :${port} manually" >&2
    fi
    sleep 0.3
  fi
}

is_running() {
  local name=$1
  local pid_file="$pid_dir/$name.pid"
  [[ -f "$pid_file" ]] || return 1
  local pid
  pid="$(cat "$pid_file")"
  kill -0 "$pid" 2>/dev/null
}

start_one() {
  local name=$1
  shift
  local port="${SERVICE_PORT[$name]:-}"
  if [[ -n "$port" ]] && port_in_use "$port" && ! is_running "$name"; then
    echo "$name port :${port} in use by a stale process (common after go run)" >&2
    free_port "$port"
  fi
  if is_running "$name"; then
    echo "$name already running (pid $(cat "$pid_dir/$name.pid"))"
    return 0
  fi
  rm -f "$pid_dir/$name.pid"
  : >"$log_dir/$name.log"
  (cd "$repo" && nohup "$@" >>"$log_dir/$name.log" 2>&1 & echo $! >"$pid_dir/$name.pid")
  local pid
  pid="$(cat "$pid_dir/$name.pid")"
  sleep 0.5
  if ! kill -0 "$pid" 2>/dev/null; then
    echo "failed to start $name (process exited; see $log_dir/$name.log)" >&2
    tail -30 "$log_dir/$name.log" >&2 || true
    rm -f "$pid_dir/$name.pid"
    return 1
  fi
  if [[ -n "$port" ]]; then
    if ! wait_for_port "$port" 180; then
      echo "failed to start $name: nothing listening on :${port} after ~45s (see $log_dir/$name.log)" >&2
      tail -30 "$log_dir/$name.log" >&2 || true
      kill "$pid" 2>/dev/null || true
      sleep 0.3
      free_port "$port"
      rm -f "$pid_dir/$name.pid"
      return 1
    fi
  fi
  echo "started $name pid $pid → $log_dir/$name.log"
  if [[ "$name" == "gateway" ]]; then
    local code
    code="$(curl -s -o /dev/null -w "%{http_code}" -X PUT "http://127.0.0.1:${port}/v1/profile" \
      -H "Authorization: Bearer probe" -H "Content-Type: application/json" -d '{}' || true)"
    if [[ "$code" != "401" ]]; then
      echo "warning: gateway /v1/profile returned HTTP ${code} (expected 401). API routes may be missing." >&2
    fi
  fi
}

stop_one() {
  local name=$1
  local pid_file="$pid_dir/$name.pid"
  local port="${SERVICE_PORT[$name]:-}"
  if is_running "$name"; then
    local pid
    pid="$(cat "$pid_file")"
    kill "$pid" 2>/dev/null || true
    for _ in 1 2 3 4 5; do
      kill -0 "$pid" 2>/dev/null || break
      sleep 0.2
    done
    if kill -0 "$pid" 2>/dev/null; then
      kill -9 "$pid" 2>/dev/null || true
    fi
    echo "stopped $name (pid $pid)"
  else
    echo "$name not running (pid file cleared)"
  fi
  rm -f "$pid_file"
  if [[ -n "$port" ]]; then
    free_port "$port"
  fi
}

cmd_start() {
  start_one identity bash "$backend/scripts/run-week3.sh" identity
  start_one moderation bash "$backend/scripts/run-week4.sh" moderation
  start_one profiles bash "$backend/scripts/run-week5.sh" profiles
  start_one matching bash "$backend/scripts/run-week5.sh" matching
  start_one chat bash "$backend/scripts/run-week8.sh" chat
  start_one calls bash "$backend/scripts/run-week8.sh" calls
  start_one presence bash "$backend/scripts/run-week8.sh" presence
  start_one gateway bash "$backend/scripts/run-week8.sh" gateway
  echo
  echo "Backend up. Frontend: make frontend-dev"
  echo "Logs: tail -f $log_dir/*.log"
  echo "Stop:  bash $backend/scripts/dev-services.sh stop"
}

cmd_stop() {
  stop_one gateway
  stop_one presence
  stop_one calls
  stop_one chat
  stop_one matching
  stop_one profiles
  stop_one moderation
  stop_one identity
}

cmd_status() {
  for name in identity moderation profiles matching chat calls presence gateway; do
    local port="${SERVICE_PORT[$name]:-}"
    if is_running "$name"; then
      echo "$name running pid $(cat "$pid_dir/$name.pid")"
    elif [[ -n "$port" ]] && port_in_use "$port"; then
      echo "$name stopped (but port :${port} still in use — run stop again or make dev-backend-stop)"
    else
      echo "$name stopped"
    fi
  done
}

usage() {
  cat <<EOF
usage: $(basename "$0") {start|stop|status|logs}

  start   — full pilot stack for the product UI (see ports in run-week*.sh)
  stop    — SIGTERM background processes and free service ports (8081–8088)
  status  — print running/stopped
  logs    — tail all service logs

Requires Postgres up and Atlas migrations applied for each service DB.

Run from any directory. Repo root: $repo
EOF
}

case "${1:-}" in
  start) cmd_start ;;
  stop) cmd_stop ;;
  status) cmd_status ;;
  logs) tail -f "$log_dir"/*.log ;;
  "" | -h | --help | help) usage ;;
  *)
    usage >&2
    exit 1
    ;;
esac
