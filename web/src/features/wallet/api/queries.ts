import { mutationOptions, queryOptions } from '@tanstack/react-query';

import { walletService } from './service';
import type { Topup, TransactionFilters } from './types';

/**
 * A top-up is only worth re-reading while the provider still owns it. Once it is
 * paid, expired or failed the answer cannot change, so the poll loop stops.
 */
export function topupPollInterval(topup: Topup | undefined): number | false {
  if (!topup) return 3000;
  return topup.status === 'pending' ? 3000 : false;
}

export const walletQueries = {
  all: () => ['wallet'] as const,
  balance: () =>
    queryOptions({
      queryKey: [...walletQueries.all(), 'balance'] as const,
      queryFn: () => walletService.getWallet()
    }),
  transactions: (filters: TransactionFilters) =>
    queryOptions({
      queryKey: [...walletQueries.all(), 'transactions', filters] as const,
      queryFn: () => walletService.getTransactions(filters)
    }),
  topup: (id: string) =>
    queryOptions({
      queryKey: [...walletQueries.all(), 'topup', id] as const,
      queryFn: () => walletService.getTopup(id),
      refetchInterval: (query) => topupPollInterval(query.state.data),
      enabled: Boolean(id)
    })
};

export const walletMutations = {
  createTopup: () =>
    mutationOptions({
      mutationFn: (amount: number) => walletService.createTopup(amount)
    })
};
