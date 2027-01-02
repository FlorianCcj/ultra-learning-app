#!/usr/bin/env bash
# Starts the built API and front, runs Playwright, then stops both.
# Called by `make e2e`, which sets the ports and the database.
set -euo pipefail
cd "$(dirname "$0")/.."

./api/bin/api &
api=$!
(cd web && exec ./node_modules/.bin/vite preview) &
web=$!
trap 'kill "$api" "$web" 2>/dev/null || true' EXIT

SMOKE_URL="http://localhost:$WEB_PORT" SMOKE_ATTEMPTS=30 ./scripts/smoke.sh
# A failed start must not let the suite run against another running product.
kill -0 "$api" && kill -0 "$web"
cd web
pnpm exec playwright test "$@"
