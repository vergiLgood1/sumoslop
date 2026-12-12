import { describe, expect, it } from 'vitest';

import { topupPollInterval } from './queries';
import type { Topup } from './types';

function topup(status: Topup['status']): Topup {
  return {
    id: 't1',
    amount: 50000,
    status,
    provider: 'sandbox',
    provider_ref: null,
    payment_url: 'http://localhost:8080/sandbox/pay/sbx_1',
    expires_at: '',
    created_at: '',
    paid_at: null
  };
}

describe('topupPollInterval', () => {
  it('keeps polling while the top-up is pending', () => {
    expect(topupPollInterval(topup('pending'))).toBe(3000);
  });

  it('stops polling once the provider settles the top-up', () => {
    expect(topupPollInterval(topup('paid'))).toBe(false);
    expect(topupPollInterval(topup('expired'))).toBe(false);
    expect(topupPollInterval(topup('failed'))).toBe(false);
  });

  it('polls for a not-yet-loaded top-up', () => {
    expect(topupPollInterval(undefined)).toBe(3000);
  });
});
