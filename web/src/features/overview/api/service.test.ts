import { afterEach, describe, expect, it, vi } from 'vitest';

import { overviewService } from './service';

function mockFetch(payload: unknown) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: true,
    status: 200,
    json: async () => payload
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('overviewService', () => {
  it('maps wire transactions including AI usage entries', async () => {
    mockFetch({
      success: true,
      time: 't',
      data: [
        {
          id: 9,
          amount: -6,
          kind: 'usage',
          created_at: '2026-12-18T08:00:00Z'
        }
      ]
    });

    const transactions = await overviewService.transactions(50);

    expect(transactions).toEqual([
      { id: 9, amount: -6, kind: 'usage', createdAt: '2026-12-18T08:00:00Z' }
    ]);
  });
});
