import { apiClient } from '@/lib/api-client';

export type OverviewSummary = {
  balance: number;
  topupsThisMonth: number;
  transactionsThisMonth: number;
  products: number;
};

export type TransactionKind = 'topup' | 'purchase' | 'refund' | 'adjustment' | 'usage';

export type OverviewTransaction = {
  id: number;
  amount: number;
  kind: TransactionKind;
  createdAt: string;
};

type WireSummary = {
  balance: number;
  topups_this_month: number;
  transactions_this_month: number;
  products: number;
};

type WireTransaction = {
  id: number;
  amount: number;
  kind: TransactionKind;
  created_at: string;
};

function toTransaction(wire: WireTransaction): OverviewTransaction {
  return {
    id: wire.id,
    amount: wire.amount,
    kind: wire.kind,
    createdAt: wire.created_at
  };
}

export const overviewService = {
  async summary(): Promise<OverviewSummary> {
    const envelope = await apiClient.get<WireSummary>('/dashboard/summary');
    return {
      balance: envelope.data.balance,
      topupsThisMonth: envelope.data.topups_this_month,
      transactionsThisMonth: envelope.data.transactions_this_month,
      products: envelope.data.products
    };
  },

  /** Ledger entries, newest first. Capped at the API's page limit. */
  async transactions(limit = 100): Promise<OverviewTransaction[]> {
    const envelope = await apiClient.get<WireTransaction[]>('/wallet/transactions', { limit });
    return envelope.data.map(toTransaction);
  }
};
