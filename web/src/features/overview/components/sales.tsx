import { Icons } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { formatDateTime, formatIDR } from '@/lib/format';
import { cn } from '@/lib/utils';

import type { OverviewTransaction } from '../api/service';
import { KIND_LABEL } from '../utils';

function KindIcon({ kind }: { kind: OverviewTransaction['kind'] }) {
  if (kind === 'topup') return <Icons.trendingUp className='size-4' />;
  if (kind === 'purchase') return <Icons.trendingDown className='size-4' />;
  if (kind === 'refund') return <Icons.clock className='size-4' />;
  if (kind === 'usage') return <Icons.sparkles className='size-4' />;
  return <Icons.adjustments className='size-4' />;
}

export function Sales({ data }: { data: OverviewTransaction[] }) {
  const recent = data.slice(0, 8);

  if (recent.length === 0) {
    return (
      <p className='text-muted-foreground py-12 text-center text-sm'>
        Belum ada transaksi. Mulai dengan top up saldo.
      </p>
    );
  }

  return (
    <ul className='divide-y'>
      {recent.map((entry) => (
        <li key={entry.id} className='flex items-center gap-3 py-3 first:pt-0 last:pb-0'>
          <span className='bg-muted text-muted-foreground flex size-9 shrink-0 items-center justify-center rounded-full'>
            <KindIcon kind={entry.kind} />
          </span>
          <div className='min-w-0 flex-1'>
            <p className='truncate text-sm font-medium'>{KIND_LABEL[entry.kind]}</p>
            <p className='text-muted-foreground truncate text-xs'>
              {formatDateTime(entry.createdAt)}
            </p>
          </div>
          <div className='text-right'>
            <p
              className={cn(
                'text-sm font-medium tabular-nums',
                entry.amount >= 0 ? 'text-emerald-600 dark:text-emerald-400' : ''
              )}
            >
              {entry.amount >= 0 ? '+' : ''}
              {formatIDR(entry.amount)}
            </p>
            <Badge variant='outline' className='mt-0.5 text-[10px]'>
              #{entry.id}
            </Badge>
          </div>
        </li>
      ))}
    </ul>
  );
}
