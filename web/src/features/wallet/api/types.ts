/** Wire shapes for the wallet and top-up endpoints. */

export type Wallet = {
  amount: number;
  currency: string;
};

export type Transaction = {
  id: number;
  amount: number;
  kind: string;
  ref_type: string | null;
  ref_id: string | null;
  created_at: string;
};

export type TransactionFilters = {
  page?: number;
  limit?: number;
  kind?: string;
};

export type TransactionsResponse = {
  total_transactions: number;
  offset: number;
  limit: number;
  transactions: Transaction[];
};

/** `pending` is the only status the poll loop keeps waiting on. */
export type TopupStatus = 'pending' | 'paid' | 'expired' | 'failed';

export type Topup = {
  id: string;
  amount: number;
  status: TopupStatus;
  provider: string;
  provider_ref: string | null;
  payment_url: string;
  expires_at: string;
  created_at: string;
  paid_at: string | null;
};
