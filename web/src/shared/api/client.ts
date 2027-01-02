import createClient from 'openapi-fetch';
import type { components, paths } from './schema.gen.ts';

type ApiErrorBody = components['schemas']['Error'];

/** An error answered by the API. `code` is stable and can be tested. */
export class ApiError extends Error {
  readonly code: string;

  constructor(body: ApiErrorBody) {
    super(body.message);
    this.name = 'ApiError';
    this.code = body.code;
  }
}

// fetch is read at each call, so that a test can replace it.
export const api = createClient<paths>({
  baseUrl: window.location.origin,
  fetch: (request) => globalThis.fetch(request),
});
