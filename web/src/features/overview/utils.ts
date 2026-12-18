import { formatShortDate } from '@/lib/format';

import type { OverviewTransaction, TransactionKind } from './api/service';

export const KIND_LABEL: Record<TransactionKind, string> = {
  topup: 'Top up',
  purchase: 'Pembelian',
  refund: 'Refund',
  adjustment: 'Penyesuaian',
  usage: 'Pemakaian'
};

/**
 * Rebuilds the wallet balance line from the ledger. The API returns newest first and does
 * not store a per-entry balance, so the series is walked backwards from today's balance.
 */
export function balanceSeries(transactions: OverviewTransaction[], currentBalance: number) {
  const ascending = [...transactions].sort((a, b) => a.createdAt.localeCompare(b.createdAt));
  const totalMoved = ascending.reduce((sum, entry) => sum + entry.amount, 0);
  let running = currentBalance - totalMoved;

  return ascending.map((entry) => {
    running += entry.amount;
    return {
      date: formatShortDate(entry.createdAt),
      balance: running
    };
  });
}

export type DailyFlow = { date: string; masuk: number; keluar: number };

function localDayKey(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}

/** Cash in and out per day for the last seven days, oldest first. */
export function weeklyFlow(transactions: OverviewTransaction[], now = new Date()): DailyFlow[] {
  const days: DailyFlow[] = [];
  const byDay = new Map<string, DailyFlow>();

  for (let offset = 6; offset >= 0; offset -= 1) {
    const day = new Date(now);
    day.setHours(0, 0, 0, 0);
    day.setDate(day.getDate() - offset);
    const bucket = { date: formatShortDate(day), masuk: 0, keluar: 0 };
    // Buckets are keyed by the viewer's local day, which is what the labels show.
    byDay.set(localDayKey(day), bucket);
    days.push(bucket);
  }

  for (const entry of transactions) {
    const bucket = byDay.get(localDayKey(new Date(entry.createdAt)));
    if (!bucket) continue;
    if (entry.amount >= 0) bucket.masuk += entry.amount;
    else bucket.keluar += Math.abs(entry.amount);
  }

  return days;
}

export type KindSlice = { kind: TransactionKind; label: string; value: number };

/** Absolute money moved per entry kind, for the composition donut. */
export function kindBreakdown(transactions: OverviewTransaction[]): KindSlice[] {
  const totals = new Map<TransactionKind, number>();

  for (const entry of transactions) {
    totals.set(entry.kind, (totals.get(entry.kind) ?? 0) + Math.abs(entry.amount));
  }

  return [...totals.entries()]
    .filter(([, value]) => value > 0)
    .map(([kind, value]) => ({ kind, label: KIND_LABEL[kind], value }))
    .sort((a, b) => b.value - a.value);
}
