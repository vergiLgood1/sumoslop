import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { AIUsagePage } from './usage';

const usage = (id: string, page: number) => ({
  id,
  model_id: 'gpt-4o-mini',
  channel: 'api',
  api_key_id: 'key-1',
  status: 'succeeded',
  prompt_tokens: 100,
  completion_tokens: 50,
  total_tokens: 150,
  cost: 6,
  failure_code: null,
  created_at: '2026-12-18T01:00:00Z',
  completed_at: '2026-12-18T01:00:01Z',
  page
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('AIUsagePage', () => {
  it('reads the page from the URL and keeps pagination in the URL', async () => {
    const user = userEvent.setup();
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = new URL(String(input), 'http://localhost');
      const page = Number(url.searchParams.get('page') ?? 1);
      return {
        ok: true,
        status: 200,
        json: async () => ({
          success: true,
          time: '2026-12-18T00:00:00Z',
          total: 12,
          data: [usage(`usage-${page}`, page)]
        })
      };
    });
    vi.stubGlobal('fetch', fetchMock);

    const client = new QueryClient({
      defaultOptions: { queries: { retry: false } }
    });
    render(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={['/dashboard/ai/usage?page=2']}>
          <AIUsagePage />
        </MemoryRouter>
      </QueryClientProvider>
    );

    expect(await screen.findByText('2 / 2')).toBeInTheDocument();
    expect(fetchMock.mock.calls[0][0]).toContain('/ai/usage?page=2&limit=10');

    await user.click(screen.getByRole('button', { name: 'Sebelumnya' }));

    await waitFor(() => {
      expect(fetchMock.mock.calls.some(([url]) => String(url).includes('page=1'))).toBe(true);
    });
    expect(await screen.findByText('1 / 2')).toBeInTheDocument();
  });
});
