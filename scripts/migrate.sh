#!/usr/bin/env bash
# Applies the migrations to DATABASE_URL. The token goes through the
# environment, never on the command line, so it does not show in the logs.
set -euo pipefail
: "${DATABASE_URL:?DATABASE_URL is required}" "${GOOSE:?run it with make migrate}"

export GOOSE_DRIVER=turso
export GOOSE_DBSTRING="$DATABASE_URL"
if [[ -n "${DATABASE_AUTH_TOKEN:-}" ]]; then
  GOOSE_DBSTRING="$DATABASE_URL?authToken=$DATABASE_AUTH_TOKEN"
fi
cd "$(dirname "$0")/../api"
# GOOSE is a command with its arguments, so it is split on purpose.
# shellcheck disable=SC2086
exec $GOOSE -dir migrations up
