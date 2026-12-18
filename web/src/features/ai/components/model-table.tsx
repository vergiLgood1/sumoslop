import { Icons } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';
import { formatIDR } from '@/lib/format';

import type { AIModel } from '../api/types';

export type ModelTableProps = {
  models: AIModel[];
  isLoading?: boolean;
  isError?: boolean;
};

export function ModelTable({ models, isLoading, isError }: ModelTableProps) {
  return (
    <div className='overflow-hidden rounded-lg border'>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Model</TableHead>
            <TableHead className='text-right'>Context window</TableHead>
            <TableHead className='text-right'>Max output</TableHead>
            <TableHead className='text-right'>Harga input / 1M</TableHead>
            <TableHead className='text-right'>Harga output / 1M</TableHead>
            <TableHead>Status</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {isLoading &&
            Array.from({ length: 3 }).map((_, index) => (
              <TableRow key={`skeleton-${index}`}>
                <TableCell>
                  <Skeleton className='h-4 w-40' />
                  <Skeleton className='mt-2 h-3 w-56' />
                </TableCell>
                <TableCell>
                  <Skeleton className='ml-auto h-4 w-20' />
                </TableCell>
                <TableCell>
                  <Skeleton className='ml-auto h-4 w-16' />
                </TableCell>
                <TableCell>
                  <Skeleton className='ml-auto h-4 w-24' />
                </TableCell>
                <TableCell>
                  <Skeleton className='ml-auto h-4 w-24' />
                </TableCell>
                <TableCell>
                  <Skeleton className='h-5 w-16' />
                </TableCell>
              </TableRow>
            ))}

          {!isLoading && isError && (
            <TableRow>
              <TableCell colSpan={6} className='text-destructive py-10 text-center'>
                Gagal memuat model. Coba muat ulang halaman.
              </TableCell>
            </TableRow>
          )}

          {!isLoading && !isError && models.length === 0 && (
            <TableRow>
              <TableCell colSpan={6} className='text-muted-foreground py-10 text-center'>
                Belum ada model yang tersedia.
              </TableCell>
            </TableRow>
          )}

          {!isLoading &&
            !isError &&
            models.map((model) => (
              <TableRow key={model.id}>
                <TableCell className='max-w-80'>
                  <p className='font-medium'>{model.display_name}</p>
                  <p className='text-muted-foreground text-xs'>{model.id}</p>
                  <p className='text-muted-foreground truncate text-xs'>
                    {model.description || '—'}
                  </p>
                </TableCell>
                <TableCell className='text-right tabular-nums'>
                  {model.context_window.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className='text-right tabular-nums'>
                  {model.max_output_tokens.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className='text-right tabular-nums'>
                  {formatIDR(model.input_price_per_1m)}
                </TableCell>
                <TableCell className='text-right tabular-nums'>
                  {formatIDR(model.output_price_per_1m)}
                </TableCell>
                <TableCell>
                  {model.is_active ? (
                    <Badge>
                      <Icons.check /> Aktif
                    </Badge>
                  ) : (
                    <Badge variant='secondary'>Nonaktif</Badge>
                  )}
                </TableCell>
              </TableRow>
            ))}
        </TableBody>
      </Table>
    </div>
  );
}
