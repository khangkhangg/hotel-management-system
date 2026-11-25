#!/usr/bin/env bash
# Starts a demo copy of the app for THIS checkout on its own ports, so several checkouts (or agents) can run side by side.
# Usage: scripts/dev-instance.sh <api-port> <web-port>     e.g. scripts/dev-instance.sh 8101 5201
# Run it in the background. When it prints "ready", sign in with http://127.0.0.1:<web-port>/api/test/login?email=lan@hotel.com
# (lan front desk, daniel manager, owner, rita revenue, tuan housekeeping, all @hotel.com). Stop it by killing the two ports.
set -e
API=${1:?api port}; WEB=${2:?web port}
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
. "$ROOT/.superpowers/env.sh" 2>/dev/null || . "/c/Projects/Hotel PMS/.superpowers/env.sh"
[ -d web/node_modules ] || (cd web && npm ci --no-audit --no-fund)
(cd api && E2E_API_PORT=$API HOTEL_DEMO=1 go run ./cmd/e2e > "/tmp/api-$API.log" 2>&1 &)
(cd web && E2E_API_PORT=$API API_ORIGIN="http://127.0.0.1:$API" npm run dev -- --host 127.0.0.1 --port "$WEB" --strictPort > "/tmp/web-$WEB.log" 2>&1 &)
for i in $(seq 1 90); do
  curl -s -o /dev/null "http://127.0.0.1:$API/api/health" && curl -s -o /dev/null "http://127.0.0.1:$WEB/sign-in" && echo "ready: api $API, web $WEB" && exit 0
  sleep 3
done
echo "not ready; see /tmp/api-$API.log and /tmp/web-$WEB.log"; exit 1
