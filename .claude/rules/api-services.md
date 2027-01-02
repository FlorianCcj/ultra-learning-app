---
paths:
  - "**/api/internal/features/*/service.go"
---
# Services — business rules and permissions

- Every business rule and every permission check lives here.
- Never import `net/http`, the `openapi` package or `database/sql`.
- Declare the repository interface the service needs, with only the methods it calls.
- Expose the errors a caller must tell apart as `Err...` variables, and wrap the cause.
- Use another feature through its service, never through its repository.

Anchor: api/internal/features/health/service.go
