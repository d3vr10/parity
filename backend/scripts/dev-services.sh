#!/usr/bin/env bash
# Start/stop local backend processes (identity, calls, gateway) in the background.
# Each run-week*.sh uses exec and blocks — use this script instead of one terminal per service.
set -euo pipefail

backend="$(cd "$(dirname "$0")/.." && pwd)"
repo="$(cd "$backend/.." && pwd)"
state_dir="$repo/.dev"
pid_dir="$state_dir/pids"
log_dir="$state_dir/logs"

mkdir -p "$pid_dir" "$log_dir"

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
  if is_running "$name"; then
    echo "$name already running (pid $(cat "$pid_dir/$name.pid"))"
    return 0
  fi
  : >"$log_dir/$name.log"
  (cd "$repo" && nohup "$@" >>"$log_dir/$name.log" 2>&1 & echo $! >"$pid_dir/$name.pid")
  sleep 0.3
  if is_running "$name"; then
    echo "started $name pid $(cat "$pid_dir/$name.pid") → $log_dir/$name.log"
  else
    echo "failed to start $name (see $log_dir/$name.log)" >&2
    tail -20 "$log_dir/$name.log" >&2 || true
    return 1
  fi
}

stop_one() {
  local name=$1
  local pid_file="$pid_dir/$name.pid"
  if ! is_running "$name"; then
    rm -f "$pid_file"
    echo "$name not running"
    return 0
  fi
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
  rm -f "$pid_file"
  echo "stopped $name"
}

cmd_start() {
  start_one identity bash "$backend/scripts/run-week3.sh" identity
  start_one calls bash "$backend/scripts/run-week2.sh" calls
  start_one gateway bash "$backend/scripts/run-week2.sh" gateway
  echo
  echo "Backend up. Frontend (foreground): make frontend-dev"
  echo "Logs: tail -f $log_dir/*.log"
  echo "Stop:  bash $backend/scripts/dev-services.sh stop"
}

cmd_stop() {
  stop_one gateway
  stop_one calls
  stop_one identity
}

cmd_status() {
  for name in identity calls gateway; do
    if is_running "$name"; then
      echo "$name running pid $(cat "$pid_dir/$name.pid")"
    else
      echo "$name stopped"
    fi
  done
}

usage() {
  cat <<EOF
usage: $(basename "$0") {start|stop|status|logs}

  start   — identity (:8082), calls (:8083), gateway (:8081) in background
  stop    — SIGTERM background processes
  status  — print running/stopped
  logs    — tail all service logs

Run from any directory. Repo root: $repo

Foreground (one terminal each, good for debugging):
  bash backend/scripts/run-week3.sh identity
  bash backend/scripts/run-week2.sh calls
  bash backend/scripts/run-week2.sh gateway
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
