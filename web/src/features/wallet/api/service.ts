import { apiClient } from '@/lib/api-client';

import type {
  Topup,
  Transaction,
  TransactionFilters,
  TransactionsResponse,
  Wallet
} from './types';

const DEFAULT_LIMIT = 10;

export const walletService = {
  async getWallet(): Promise<Wallet> {
    const envelope = await apiClient.get<Wallet>('/wallet');
    return envelope.data;
  },

  async getTransactions(filters: TransactionFilters = {}): Promise<TransactionsResponse> {
    const page = filters.page && filters.page > 0 ? filters.page : 1;
    const limit = filters.limit && filters.limit > 0 ? filters.limit : DEFAULT_LIMIT;

    const envelope = await apiClient.get<Transaction[]>('/wallet/transactions', {
      page,
      limit,
      kind: filters.kind
    });

    return {
      total_transactions: envelope.total ?? envelope.data.length,
      offset: (page - 1) * limit,
      limit,
      transactions: envelope.data
    };
  },

  async createTopup(amount: number): Promise<Topup> {
    const envelope = await apiClient.post<Topup>('/topups', { amount });
    return envelope.data;
  },

  async getTopup(id: string): Promise<Topup> {
    const envelope = await apiClient.get<Topup>(`/topups/${id}`);
    return envelope.data;
  }
};
