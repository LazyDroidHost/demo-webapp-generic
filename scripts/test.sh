#!/usr/bin/env bash
# Starts the web app on this computer the way LazyDroidHost does, and checks that it keeps its data over a restart.
set -euo pipefail
cd "$(dirname "$0")/.."

work="$(mktemp -d)"
trap 'kill "${pid:-}" 2>/dev/null || true; rm -rf "$work"' EXIT
go build -o "$work/button" .

export HOST=127.0.0.1 PORT="${PORT:-18080}" LDH_DATA="$work/data" LDH_VERSION=test
mkdir "$LDH_DATA"
url="http://$HOST:$PORT"

start() {
  "$work/button" &
  pid=$!
  for _ in $(seq 50); do
    curl -fsS "$url/healthz" >/dev/null 2>&1 && return
    sleep 0.1
  done
  echo "It doesn't start." >&2
  exit 1
}
stop() {
  kill -TERM "$pid"
  wait "$pid" # Ends the script if the web app didn't end cleanly.
}

start
curl -fsS "$url/" | grep -q "<html"
curl -fsS -X POST "$url/api/press" | grep -q '"count":1'
stop
start
curl -fsS -X POST "$url/api/press" | grep -q '"count":2'
curl -fsS "$url/api/about" | grep -q '"version":"test"'
stop
echo "All fine."
