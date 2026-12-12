import { afterEach, describe, expect, it, vi } from 'vitest';

import { walletService } from './service';

const topup = {
  id: 't1',
  amount: 50000,
  status: 'pending',
  provider: 'sandbox',
  provider_ref: 'sbx_1',
  payment_url: 'http://localhost:8080/sandbox/pay/sbx_1',
  expires_at: '2026-12-12T01:00:00Z',
  created_at: '2026-12-12T00:00:00Z',
  paid_at: null
};

function mockFetch(payload: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => payload
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('walletService', () => {
  it('reads the wallet balance', async () => {
    mockFetch({ success: true, time: 't', data: { amount: 50000, currency: 'IDR' } });

    await expect(walletService.getWallet()).resolves.toEqual({ amount: 50000, currency: 'IDR' });
  });

  it('createTopup returns the payment url', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: topup }, 201);

    const res = await walletService.createTopup(50000);

    expect(res.payment_url).toContain('/sandbox/pay/');

    const [url, init] = fetchMock.mock.calls[0];
    expect(String(url)).toContain('/topups');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body)).toEqual({ amount: 50000 });
  });

  it('getTopup reports the status the poll loop waits on', async () => {
    mockFetch({ success: true, time: 't', data: { ...topup, status: 'paid' } });

    const res = await walletService.getTopup('t1');

    expect(res.status).toBe('paid');
  });

  it('maps the transaction page and forwards the kind filter', async () => {
    const fetchMock = mockFetch({
      success: true,
      time: 't',
      total: 1,
      data: [
        {
          id: 7,
          amount: 50000,
          kind: 'topup',
          ref_type: 'topup',
          ref_id: 't1',
          created_at: '2026-12-12T00:00:00Z'
        }
      ]
    });

    const res = await walletService.getTransactions({ page: 2, limit: 5, kind: 'topup' });

    expect(res.transactions[0]).toMatchObject({ id: 7, amount: 50000, kind: 'topup' });
    expect(res.total_transactions).toBe(1);
    expect(res.offset).toBe(5);
    expect(res.limit).toBe(5);

    const [url] = fetchMock.mock.calls[0];
    expect(String(url)).toContain('page=2');
    expect(String(url)).toContain('limit=5');
    expect(String(url)).toContain('kind=topup');
  });

  it('falls back to the first page when the requested page is unusable', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', total: 0, data: [] });

    const res = await walletService.getTransactions({ page: 0 });

    expect(res.offset).toBe(0);
    expect(res.limit).toBe(10);
    expect(String(fetchMock.mock.calls[0][0])).toContain('page=1');
  });
});
