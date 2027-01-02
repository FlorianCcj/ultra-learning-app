---
paths:
  - "**/api/internal/features/*/handler.go"
---
# Handlers — translate between HTTP and the service

- Only translate: no business rule and no permission check here.
- Implement the strict interface generated from `openapi.yaml`. Embed the new handler in `handlers`, in `api/cmd/api/main.go`.
- Call the service of the feature. Never import a repository, a `*db` package or `database/sql`.
- Turn each known service error (`errors.Is`) into a response of the contract. Return an unknown error as is: the server logs it and answers 500.

Anchor: api/internal/features/health/handler.go
