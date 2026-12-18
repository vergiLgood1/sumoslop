import { describe, expect, it } from 'vitest';

import type { OverviewTransaction } from './api/service';
import { balanceSeries, kindBreakdown, weeklyFlow } from './utils';

const tx = (id: number, amount: number, kind: OverviewTransaction['kind'], at: string) => ({
  id,
  amount,
  kind,
  createdAt: at
});

describe('overview utils', () => {
  it('buckets entries into the viewer local day', () => {
    const now = new Date('2026-12-12T13:00:00+07:00');
    const flow = weeklyFlow(
      [tx(1, 50000, 'topup', '2026-12-12T06:00:00Z')],
      now
    );

    const today = flow.at(-1);
    expect(today?.masuk).toBe(50000);
    expect(flow).toHaveLength(7);
  });

  it('rebuilds a balance series that ends at the current balance', () => {
    const series = balanceSeries(
      [
        tx(2, -10000, 'purchase', '2026-12-12T08:00:00Z'),
        tx(1, 50000, 'topup', '2026-12-11T08:00:00Z')
      ],
      40000
    );

    expect(series.map((point) => point.balance)).toEqual([50000, 40000]);
  });

  it('sums absolute amounts per kind, biggest first', () => {
    const slices = kindBreakdown([
      tx(1, 50000, 'topup', '2026-12-12T08:00:00Z'),
      tx(2, -10000, 'purchase', '2026-12-12T09:00:00Z')
    ]);

    expect(slices.map((slice) => slice.kind)).toEqual(['topup', 'purchase']);
    expect(slices[0].value).toBe(50000);
  });

  it('labels AI usage as Pemakaian in the ledger breakdown', () => {
    const slices = kindBreakdown([tx(1, -6, 'usage', '2026-12-18T08:00:00Z')]);

    expect(slices).toEqual([{ kind: 'usage', label: 'Pemakaian', value: 6 }]);
  });
});
