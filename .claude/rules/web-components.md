---
paths:
  - "**/web/src/features/**/*.tsx"
---
# Components — what the person sees

- Read and write data through a hook of the feature. Never call the API client or `fetch`.
- Handle the three states of a read: pending, error, data.
- Write visible text in French. Announce a state with `role="status"` and an error with `role="alert"`.
- One exported component per file, named like the file.

Anchor: web/src/features/health/HealthStatus.tsx
