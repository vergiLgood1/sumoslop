import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';
import { formatDateTime, formatIDR } from '@/lib/format';

import type { AIUsage } from '../api/types';

const channelLabel: Record<AIUsage['channel'], string> = {
  api: 'API',
  playground: 'Playground'
};

const statusLabel: Record<AIUsage['status'], string> = {
  pending: 'Diproses',
  succeeded: 'Berhasil',
  failed: 'Gagal'
};

const statusVariant: Record<
  AIUsage['status'],
  'default' | 'secondary' | 'destructive'
> = {
  pending: 'secondary',
  succeeded: 'default',
  failed: 'destructive'
};

const failureLabel: Record<string, string> = {
  upstream_error: 'Provider gagal',
  invalid_usage: 'Usage tidak valid',
  context_length_exceeded: 'Melebihi context',
  hold_expired: 'Hold kedaluwarsa',
  insufficient_balance: 'Saldo tidak cukup'
};

export type UsageTableProps = {
  items: AIUsage[];
  total: number;
  page: number;
  limit: number;
  isLoading?: boolean;
  isError?: boolean;
  onPageChange: (page: number) => void;
};

export function UsageTable({
  items,
  total,
  page,
  limit,
  isLoading,
  isError,
  onPageChange
}: UsageTableProps) {
  const totalPages = Math.max(1, Math.ceil(total / Math.max(1, limit)));

  return (
    <div className='space-y-4'>
      <div className='overflow-hidden rounded-lg border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Waktu</TableHead>
              <TableHead>Model</TableHead>
              <TableHead>Channel</TableHead>
              <TableHead className='text-right'>Token input</TableHead>
              <TableHead className='text-right'>Token output</TableHead>
              <TableHead className='text-right'>Total token</TableHead>
              <TableHead className='text-right'>Biaya</TableHead>
              <TableHead>Status</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading &&
              Array.from({ length: 5 }).map((_, index) => (
                <TableRow key={`skeleton-${index}`}>
                  <TableCell>
                    <Skeleton className='h-4 w-32' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-28' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-20' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-4 w-14' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-4 w-14' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-4 w-14' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-4 w-20' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-5 w-16' />
                  </TableCell>
                </TableRow>
              ))}

            {!isLoading && isError && (
              <TableRow>
                <TableCell colSpan={8} className='text-destructive py-10 text-center'>
                  Gagal memuat usage. Coba muat ulang halaman.
                </TableCell>
              </TableRow>
            )}

            {!isLoading && !isError && items.length === 0 && (
              <TableRow>
                <TableCell colSpan={8} className='text-muted-foreground py-10 text-center'>
                  Belum ada pemakaian AI.
                </TableCell>
              </TableRow>
            )}

            {!isLoading &&
              !isError &&
              items.map((item) => (
                <TableRow key={item.id}>
                  <TableCell className='text-muted-foreground'>
                    {formatDateTime(item.created_at)}
                  </TableCell>
                  <TableCell className='font-mono text-xs'>{item.model_id}</TableCell>
                  <TableCell>{channelLabel[item.channel] ?? item.channel}</TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {item.prompt_tokens.toLocaleString('id-ID')}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {item.completion_tokens.toLocaleString('id-ID')}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {item.total_tokens.toLocaleString('id-ID')}
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>
                    {formatIDR(item.cost)}
                  </TableCell>
                  <TableCell>
                    <div className='flex flex-col items-start gap-1'>
                      <Badge variant={statusVariant[item.status]}>
                        {statusLabel[item.status] ?? item.status}
                      </Badge>
                      {item.status === 'failed' && item.failure_code && (
                        <span className='text-muted-foreground text-xs'>
                          {failureLabel[item.failure_code] ?? item.failure_code}
                        </span>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))}
          </TableBody>
        </Table>
      </div>

      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='text-muted-foreground text-sm'>
          Menampilkan {items.length} dari {total} pemakaian
        </p>
        <div className='flex items-center gap-2'>
          <Button
            variant='outline'
            size='sm'
            disabled={page <= 1 || isLoading}
            onClick={() => onPageChange(page - 1)}
          >
            Sebelumnya
          </Button>
          <span className='text-muted-foreground text-sm tabular-nums'>
            {page} / {totalPages}
          </span>
          <Button
            variant='outline'
            size='sm'
            disabled={page >= totalPages || isLoading}
            onClick={() => onPageChange(page + 1)}
          >
            Berikutnya
          </Button>
        </div>
      </div>
    </div>
  );
}
