---
paths:
  - "**/web/src/features/**/use*.ts"
  - "**/web/src/shared/api/**"
---
# Front data — hooks and API client

- One hook per read or write, in `use<Name>.ts`, built on TanStack Query.
- Call the typed `api` client, never `fetch`. Pass the query's `signal`.
- Throw `ApiError` when the API answers an error. Test its `code`, never its message.

Anchor: web/src/features/health/useHealth.ts
