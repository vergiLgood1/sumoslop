import { formatDateTime, formatIDR } from '@/lib/format';
import { Button } from '@/components/ui/button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';

import type { Transaction } from '../api/types';

const kindCopy: Record<string, string> = {
  topup: 'Top up',
  usage: 'Pemakaian'
};

const kindOptions = [
  { value: 'all', label: 'Semua jenis' },
  { value: 'topup', label: 'Top up' },
  { value: 'usage', label: 'Pemakaian' }
];

export type TransactionTableProps = {
  transactions: Transaction[];
  total: number;
  page: number;
  limit: number;
  kind: string;
  isLoading?: boolean;
  isError?: boolean;
  onKindChange: (value: string) => void;
  onPageChange: (page: number) => void;
};

export function TransactionTable({
  transactions,
  total,
  page,
  limit,
  kind,
  isLoading,
  isError,
  onKindChange,
  onPageChange
}: TransactionTableProps) {
  const totalPages = Math.max(1, Math.ceil(total / limit));

  return (
    <div className='space-y-4'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='text-sm font-medium'>Riwayat transaksi</p>
        <Select value={kind} onValueChange={(value) => onKindChange(String(value))}>
          <SelectTrigger className='w-40' aria-label='Filter jenis transaksi'>
            <SelectValue>
              {(value) => kindOptions.find((option) => option.value === value)?.label ?? 'Semua jenis'}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {kindOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className='overflow-hidden rounded-lg border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Waktu</TableHead>
              <TableHead>Jenis</TableHead>
              <TableHead className='text-right'>Jumlah</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading &&
              Array.from({ length: Math.min(limit, 5) }).map((_, index) => (
                <TableRow key={`skeleton-${index}`}>
                  <TableCell>
                    <Skeleton className='h-4 w-32' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-20' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-4 w-24' />
                  </TableCell>
                </TableRow>
              ))}

            {!isLoading && isError && (
              <TableRow>
                <TableCell colSpan={3} className='text-destructive py-10 text-center'>
                  Gagal memuat transaksi. Coba muat ulang halaman.
                </TableCell>
              </TableRow>
            )}

            {!isLoading && !isError && transactions.length === 0 && (
              <TableRow>
                <TableCell colSpan={3} className='text-muted-foreground py-10 text-center'>
                  Belum ada transaksi.
                </TableCell>
              </TableRow>
            )}

            {!isLoading &&
              !isError &&
              transactions.map((transaction) => {
                const incoming = transaction.amount >= 0;
                return (
                  <TableRow key={transaction.id}>
                    <TableCell className='text-muted-foreground'>
                      {formatDateTime(transaction.created_at)}
                    </TableCell>
                    <TableCell>{kindCopy[transaction.kind] ?? transaction.kind}</TableCell>
                    <TableCell
                      className={`text-right tabular-nums ${incoming ? 'text-emerald-600 dark:text-emerald-400' : 'text-destructive'}`}
                    >
                      {incoming ? '+' : '-'}
                      {formatIDR(Math.abs(transaction.amount))}
                    </TableCell>
                  </TableRow>
                );
              })}
          </TableBody>
        </Table>
      </div>

      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='text-muted-foreground text-sm'>
          Menampilkan {transactions.length} dari {total} transaksi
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
