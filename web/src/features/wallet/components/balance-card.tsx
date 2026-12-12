import { Icons } from '@/components/icons';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { formatIDR } from '@/lib/format';

import type { Wallet } from '../api/types';

export type BalanceCardProps = {
  wallet?: Wallet;
  isLoading?: boolean;
  isError?: boolean;
  onTopup: () => void;
};

export function BalanceCard({ wallet, isLoading, isError, onTopup }: BalanceCardProps) {
  return (
    <Card>
      <CardHeader>
        <CardDescription>Saldo tersedia</CardDescription>
        <CardTitle className='text-3xl tabular-nums'>
          {isLoading ? (
            <Skeleton className='h-9 w-40' />
          ) : isError || !wallet ? (
            '—'
          ) : (
            formatIDR(wallet.amount)
          )}
        </CardTitle>
      </CardHeader>
      <CardContent className='flex flex-wrap items-center justify-between gap-3'>
        <p className='text-muted-foreground text-sm'>
          {isError
            ? 'Saldo tidak bisa dimuat. Coba muat ulang halaman.'
            : 'Saldo dipakai untuk container dan panggilan AI. Top up dulu sebelum deploy.'}
        </p>
        <Button onClick={onTopup} disabled={isError}>
          <Icons.add /> Top up
        </Button>
      </CardContent>
    </Card>
  );
}
