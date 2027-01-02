#!/usr/bin/env bash
# Runs only the given test files, Go or TypeScript, with paths from the root.
set -euo pipefail
cd "$(dirname "$0")/.."

packages=()
specs=()
for file in "$@"; do
  case "$file" in
    api/*_test.go) packages+=("./$(dirname "${file#api/}")") ;;
    web/src/*.test.ts | web/src/*.test.tsx) specs+=("${file#web/}") ;;
    *) echo "not a test file: $file" >&2; exit 2 ;;
  esac
done
if [[ ${#packages[@]} -eq 0 && ${#specs[@]} -eq 0 ]]; then
  echo "usage: $0 <test files>" >&2
  exit 2
fi

if [[ ${#packages[@]} -gt 0 ]]; then (cd api && CGO_ENABLED=0 go test "${packages[@]}"); fi
if [[ ${#specs[@]} -gt 0 ]]; then (cd web && pnpm exec vitest run "${specs[@]}"); fi
