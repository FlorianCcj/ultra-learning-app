#!/usr/bin/env bash
# Waits until the URL given as first argument answers, 30 seconds at most.
set -euo pipefail

for _ in {1..30}; do
  if curl -fsS -o /dev/null --max-time 2 "$1" 2>/dev/null; then exit 0; fi
  sleep 1
done
echo "no answer from $1" >&2
exit 1
