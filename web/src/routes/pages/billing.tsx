import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { useLocation, useSearchParams } from 'react-router';
import { toast } from 'sonner';

import PageContainer from '@/components/layout/page-container';
import { walletMutations, walletQueries } from '@/features/wallet/api/queries';
import { BalanceCard } from '@/features/wallet/components/balance-card';
import { PricingPlans } from '@/features/wallet/components/pricing-plans';
import { TopupDialog } from '@/features/wallet/components/topup-dialog';
import { TransactionTable } from '@/features/wallet/components/transaction-table';
import { ApiError } from '@/lib/api-error';

const PAGE_SIZE = 10;

export function BillingPage() {
  const queryClient = useQueryClient();
  const isManagedPayment = useLocation().pathname === '/dashboard/managed-payment';

  // The transaction page and kind filter live in the URL so a reload keeps them.
  const [searchParams, setSearchParams] = useSearchParams();
  const page = Math.max(1, Number(searchParams.get('page')) || 1);
  const kind = searchParams.get('kind') ?? 'all';

  const [dialogOpen, setDialogOpen] = useState(false);
  const [topupId, setTopupId] = useState<string | null>(null);

  const balance = useQuery(walletQueries.balance());
  const transactions = useQuery(
    walletQueries.transactions({
      page,
      limit: PAGE_SIZE,
      kind: kind === 'all' ? undefined : kind
    })
  );
  const topup = useQuery(walletQueries.topup(topupId ?? ''));

  const create = useMutation({
    ...walletMutations.createTopup(),
    onSuccess: (created) => setTopupId(created.id),
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal membuat top up');
    }
  });

  function setFilter(next: Record<string, string>) {
    const params = new URLSearchParams(searchParams);
    for (const [key, value] of Object.entries(next)) {
      if (value) params.set(key, value);
      else params.delete(key);
    }
    setSearchParams(params, { replace: true });
  }

  // The poll loop stops on its own once the provider settles the top-up; this is
  // where the settled answer reaches the balance and the person watching it.
  const status = topup.data?.status;
  useEffect(() => {
    if (!status || status === 'pending') return;

    if (status === 'paid') toast.success('Pembayaran diterima, saldo bertambah');
    else toast.error('Pembayaran tidak selesai, saldo tidak berubah');

    void queryClient.invalidateQueries({ queryKey: ['wallet'] });
    setTopupId(null);
    setDialogOpen(false);
  }, [status, queryClient]);

  return (
    <PageContainer
      pageTitle={isManagedPayment ? 'Managed Payment' : 'Billing'}
      pageDescription={
        isManagedPayment
          ? 'Top up saldo lewat payment sandbox.'
          : 'Saldo, riwayat transaksi, dan top up lewat payment sandbox.'
      }
    >
      <div className='space-y-6'>
        <BalanceCard
          wallet={balance.data}
          isLoading={balance.isLoading}
          isError={balance.isError}
          onTopup={() => {
            setTopupId(null);
            setDialogOpen(true);
          }}
        />

        <PricingPlans
          onChoose={() => {
            setTopupId(null);
            setDialogOpen(true);
          }}
        />

        <TransactionTable
          transactions={transactions.data?.transactions ?? []}
          total={transactions.data?.total_transactions ?? 0}
          page={page}
          limit={PAGE_SIZE}
          kind={kind}
          isLoading={transactions.isLoading}
          isError={transactions.isError}
          onKindChange={(value) => setFilter({ kind: value === 'all' ? '' : value, page: '1' })}
          onPageChange={(value) => setFilter({ page: String(value) })}
        />
      </div>

      <TopupDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        onSubmit={(amount) => create.mutate(amount)}
        isPending={create.isPending}
        topup={topup.data}
        error={create.error instanceof ApiError ? create.error.message : null}
      />
    </PageContainer>
  );
}
