#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIND_HOST="${BIND_HOST:-0.0.0.0}"
PORT="${PORT:-8080}"
LAN_HOST="${LAN_HOST:-}"

if [[ ! -f "$ROOT_DIR/web/dist/index.html" ]]; then
  echo "frontend dist not found, building first..."
  "$ROOT_DIR/scripts/build_all.sh"
fi

if [[ -z "$LAN_HOST" ]]; then
  if command -v hostname >/dev/null 2>&1; then
    LAN_HOST="$(hostname -I 2>/dev/null | awk '{print $1}' || true)"
  fi
  LAN_HOST="${LAN_HOST:-127.0.0.1}"
fi

if [[ -z "${HTTP_ADDR:-}" ]]; then
  while command -v ss >/dev/null 2>&1 && ss -ltn "( sport = :$PORT )" 2>/dev/null | grep -q LISTEN; do
    echo "port $PORT is occupied, trying $((PORT + 1))..."
    PORT=$((PORT + 1))
  done
  export HTTP_ADDR="${BIND_HOST}:${PORT}"
fi

ACCESS_HOST="$LAN_HOST"
if [[ "$BIND_HOST" != "0.0.0.0" && "$BIND_HOST" != "::" ]]; then
  ACCESS_HOST="$BIND_HOST"
fi

echo "starting industry-intel on http://${ACCESS_HOST}:${HTTP_ADDR##*:}"

cd "$ROOT_DIR"
go run ./cmd/industry-intel serve
