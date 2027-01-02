#!/usr/bin/env bash
# Creates the local database DB_NAME. An existing one is kept as is, unless
# --reset is given. It only talks to the local server.
set -euo pipefail
: "${DB_NAME:?DB_NAME is required}" "${TEST_LIBSQL_ADMIN_URL:?TEST_LIBSQL_ADMIN_URL is required}"

case "$TEST_LIBSQL_ADMIN_URL" in
  http://127.0.0.1:* | http://localhost:*) ;;
  *) echo "not a local server: $TEST_LIBSQL_ADMIN_URL" >&2; exit 1 ;;
esac

if [[ "${1:-}" == --reset ]]; then
  curl -sS -o /dev/null -X DELETE "$TEST_LIBSQL_ADMIN_URL/v1/namespaces/$DB_NAME"
fi

answer=$(curl -sS -X POST -H 'Content-Type: application/json' -d '{}' \
  "$TEST_LIBSQL_ADMIN_URL/v1/namespaces/$DB_NAME/create")
case "$answer" in
  *error*"already exists"*) echo "database $DB_NAME already exists" ;;
  *error*) echo "create $DB_NAME: $answer" >&2; exit 1 ;;
  *) echo "database $DB_NAME created" ;;
esac
