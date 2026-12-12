import type { ReactNode } from 'react';

import { Icons } from '@/components/icons';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

type QueryLike = {
  isError?: boolean;
  error?: unknown;
  isLoading?: boolean;
  isPending?: boolean;
};

/**
 * One dashboard section. Each card owns its own loading and failure state, so a broken
 * chart never blanks the rest of the page. The data is fetched by the page (one place to
 * invalidate) and only the presentation lives here.
 */
export function SectionCard({
  title,
  description,
  action,
  query,
  skeleton,
  children
}: {
  title: string;
  description?: string;
  action?: ReactNode;
  query?: QueryLike;
  skeleton?: ReactNode;
  children: ReactNode;
}) {
  const failed = Boolean(query?.isError);
  const loading = Boolean(query?.isLoading || query?.isPending);

  return (
    <Card className='min-w-0'>
      <CardHeader className='flex flex-row items-start justify-between gap-3'>
        <div className='space-y-1'>
          <CardTitle>{title}</CardTitle>
          {description && <CardDescription>{description}</CardDescription>}
        </div>
        {action}
      </CardHeader>
      <CardContent>
        {failed ? (
          <div role='alert' className='flex flex-col items-center gap-2 py-10 text-center'>
            <Icons.warning className='text-muted-foreground size-6' />
            <p className='text-sm font-medium'>Gagal memuat data</p>
            <p className='text-muted-foreground max-w-xs text-xs'>
              Bagian lain tetap bisa dipakai. Coba muat ulang halaman ini.
            </p>
          </div>
        ) : loading ? (
          skeleton ?? (
            <div role='status' aria-label={`Memuat ${title}`} className='space-y-3'>
              <Skeleton className='h-4 w-1/3' />
              <Skeleton className='h-40 w-full' />
            </div>
          )
        ) : (
          children
        )}
      </CardContent>
    </Card>
  );
}
