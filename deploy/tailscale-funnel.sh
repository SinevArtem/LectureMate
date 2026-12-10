#!/usr/bin/env bash
set -euo pipefail

TS_DIR="${TAILSCALE_BIN_DIR:-$HOME/.local/bin}"
TS="$TS_DIR/tailscale"
TSD="$TS_DIR/tailscaled"
STATE_DIR="$HOME/.local/state/tailscale"
SOCKET="$STATE_DIR/tailscaled.sock"
PORT="${LECTUREMATE_PORT:-8080}"
HOSTNAME="${TS_HOSTNAME:-lecturemate}"

mkdir -p "$STATE_DIR"

if ! "$TS" --socket="$SOCKET" status >/dev/null 2>&1; then
  echo "Запуск tailscaled в пользовательском режиме…"
  nohup "$TSD" --tun=userspace-networking --statedir="$STATE_DIR" --socket="$SOCKET" --port=41641 \
    > "$STATE_DIR/tailscaled.out" 2>&1 &
  for _ in $(seq 1 30); do
    [[ -S "$SOCKET" ]] && break
    sleep 0.5
  done
fi

"$TS" --socket="$SOCKET" up --hostname="$HOSTNAME" --accept-dns=false
"$TS" --socket="$SOCKET" funnel --bg --https=443 "http://127.0.0.1:${PORT}"

echo
echo "Постоянный публичный адрес:"
"$TS" --socket="$SOCKET" funnel status
