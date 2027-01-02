---
paths:
  - "**/api/**/*_test.go"
  - "**/web/src/**/*.test.ts"
  - "**/web/src/**/*.test.tsx"
  - "**/web/e2e/**"
---
# Tests — where each layer is tested

- Service: `service_test.go`, with the repository replaced by a stub written in the test file.
- Repository: `repository_test.go`, on a real migrated database from `dbtest.New(t)`. Never mock the database.
- Component: `<Component>.test.tsx` next to it, with `fetch` replaced. Assert what the person reads, by role or text.
- End to end: `web/e2e/<story-id>.spec.ts`, on the built product.
- Name a test after its criterion: `AC1 — <what is proven>` (in Go, with `t.Run`).
- Run only the files you touch: `./scripts/test-files.sh <files>`. Go repository tests need `make db-up`.

Anchor: api/internal/features/health/repository_test.go
