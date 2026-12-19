#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
work=$(mktemp -d)
ln -s "$root/configs" "$work/"
(cd "$work" && POS_DEMO=1 POS_ADDR=127.0.0.1:18082 GIN_MODE=release exec "$root/posgo") >"$work/server.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true' EXIT
for i in {1..60}; do
  if ! kill -0 "$pid"; then cat "$work/server.log"; exit 1; fi
  if curl -fs http://127.0.0.1:18082/health/ready >/dev/null; then break; fi
  sleep .15
done
grep -q 'RUNNING' "$work/server.log" || { cat "$work/server.log"; exit 1; }
node scripts/smoke.cjs
node scripts/promotion-smoke.cjs
node scripts/payment-smoke.cjs
node scripts/customer-smoke.cjs
