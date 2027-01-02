#!/usr/bin/env bash
# Checks that the page, the API and the database answer at SMOKE_URL.
# SMOKE_VERSION, when set, must be the version the API reports.
set -euo pipefail
: "${SMOKE_URL:?SMOKE_URL is required}"

check() {
  local page health
  page=$(curl -fsS --max-time 10 "$SMOKE_URL/") || return 1
  [[ "$page" == *'<div id="root">'* ]] || return 1
  health=$(curl -fsS --max-time 10 "$SMOKE_URL/api/health") || return 1
  [[ "$health" == *'"status":"ok"'* ]] || return 1
  [[ -z "${SMOKE_VERSION:-}" || "$health" == *"\"version\":\"$SMOKE_VERSION\""* ]]
}

for ((i = 0; i < ${SMOKE_ATTEMPTS:-5}; i++)); do
  if check 2>/dev/null; then
    echo "smoke: ok $SMOKE_URL"
    exit 0
  fi
  sleep 1
done
echo "smoke: FAILED $SMOKE_URL" >&2
exit 1
