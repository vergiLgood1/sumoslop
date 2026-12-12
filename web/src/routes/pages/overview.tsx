import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { formatIDR } from '@/lib/format';

import { overviewService } from '@/features/overview/api/service';
import { AreaStats } from '@/features/overview/components/area-stats';
import { BarStats } from '@/features/overview/components/bar-stats';
import { PieStats } from '@/features/overview/components/pie-stats';
import { Sales } from '@/features/overview/components/sales';
import { SectionCard } from '@/features/overview/components/section-card';
import { balanceSeries, kindBreakdown, weeklyFlow } from '@/features/overview/utils';

type Tile = {
  label: string;
  value: string;
  hint: string;
  icon: keyof typeof Icons;
};

export function OverviewPage() {
  const summaryQuery = useQuery({
    queryKey: ['overview', 'summary'],
    queryFn: overviewService.summary
  });

  const transactionsQuery = useQuery({
    queryKey: ['overview', 'transactions'],
    queryFn: () => overviewService.transactions(100)
  });

  const transactions = transactionsQuery.data ?? [];

  const balanceLine = useMemo(
    () => balanceSeries(transactions, summaryQuery.data?.balance ?? 0),
    [transactions, summaryQuery.data?.balance]
  );
  const flow = useMemo(() => weeklyFlow(transactions), [transactions]);
  const breakdown = useMemo(() => kindBreakdown(transactions), [transactions]);

  const tiles: Tile[] = [
    {
      label: 'Saldo wallet',
      value: formatIDR(summaryQuery.data?.balance ?? 0),
      hint: 'Saldo aktif saat ini',
      icon: 'billing'
    },
    {
      label: 'Top up bulan ini',
      value: formatIDR(summaryQuery.data?.topupsThisMonth ?? 0),
      hint: 'Total top up yang sudah dibayar',
      icon: 'trendingUp'
    },
    {
      label: 'Transaksi bulan ini',
      value: String(summaryQuery.data?.transactionsThisMonth ?? 0),
      hint: 'Jumlah entri ledger',
      icon: 'clock'
    },
    {
      label: 'Produk',
      value: String(summaryQuery.data?.products ?? 0),
      hint: 'Katalog yang tersedia',
      icon: 'product'
    }
  ];

  return (
    <PageContainer
      pageTitle='Overview'
      pageDescription='Ringkasan wallet, arus kas, dan aktivitas terakhir.'
    >
      <div className='grid gap-4 sm:grid-cols-2 xl:grid-cols-4'>
        {tiles.map((tile) => {
          const Icon = Icons[tile.icon];
          return (
            <Card key={tile.label}>
              <CardHeader className='flex flex-row items-center justify-between gap-2 pb-2'>
                <CardTitle className='text-muted-foreground text-sm font-medium'>
                  {tile.label}
                </CardTitle>
                <Icon className='text-muted-foreground size-4' />
              </CardHeader>
              <CardContent className='space-y-1'>
                {summaryQuery.isLoading ? (
                  <Skeleton className='h-8 w-28' />
                ) : (
                  <p className='text-2xl font-semibold tracking-tight tabular-nums'>{tile.value}</p>
                )}
                <p className='text-muted-foreground text-xs'>{tile.hint}</p>
              </CardContent>
            </Card>
          );
        })}
      </div>

      <div className='mt-4 grid gap-4 lg:grid-cols-3'>
        <div className='lg:col-span-2'>
          <SectionCard
            title='Pergerakan saldo'
            description='Dihitung dari 100 entri ledger terakhir.'
            query={transactionsQuery}
          >
            <AreaStats data={balanceLine} />
          </SectionCard>
        </div>
        <SectionCard title='Komposisi transaksi' description='Berdasarkan jenis entri.' query={transactionsQuery}>
          <PieStats data={breakdown} />
        </SectionCard>
      </div>

      <div className='mt-4 grid gap-4 lg:grid-cols-3'>
        <div className='lg:col-span-2'>
          <SectionCard title='Arus kas 7 hari' description='Masuk dan keluar per hari.' query={transactionsQuery}>
            <BarStats data={flow} />
          </SectionCard>
        </div>
        <SectionCard title='Transaksi terakhir' description='Delapan entri terbaru.' query={transactionsQuery}>
          <Sales data={transactions} />
        </SectionCard>
      </div>
    </PageContainer>
  );
}
