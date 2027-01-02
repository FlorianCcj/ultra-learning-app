---
paths:
  - "**/api/internal/features/*/repository.go"
  - "**/api/internal/features/*/queries.sql"
  - "**/api/migrations/**"
---
# Data access — queries, repositories and migrations

- Write all SQL in the feature's `queries.sql`, never in Go. A new feature gets its own entry in `api/sqlc.yaml`. Then run `make generate`.
- The repository wraps the generated queries, adds context to errors and returns the feature's types, not the generated ones.
- Create a migration with `make migration name=<what_it_does>`. Never change one that is merged: write a new one.
- A migration must also work with the previous version of the API. Point out in the PR any migration that deletes data.
- No `CREATE TEMP TABLE`: libSQL refuses it. No network call inside a transaction: there is one writer at a time.

Anchor: api/internal/features/health/repository.go
