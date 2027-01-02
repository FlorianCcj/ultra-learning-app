import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { afterEach, expect, test, vi } from 'vitest';
import { HealthStatus } from './HealthStatus.tsx';

function renderWithResponse(response: Response) {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response));
  render(
    <QueryClientProvider client={new QueryClient()}>
      <HealthStatus />
    </QueryClientProvider>,
  );
}

afterEach(() => vi.unstubAllGlobals());

test('says the service works when the API answers', async () => {
  renderWithResponse(Response.json({ status: 'ok', version: 'dev' }));
  expect(await screen.findByText('Le service fonctionne.')).toBeInTheDocument();
});

test('says the service is down when the API answers an error', async () => {
  renderWithResponse(Response.json({ code: 'service_unavailable', message: '' }, { status: 503 }));
  expect(await screen.findByRole('alert')).toHaveTextContent('Le service ne répond pas.');
});
