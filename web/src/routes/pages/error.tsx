import { Link, useRouteError } from 'react-router';

import { Button } from '@/components/ui/button';

export function ErrorPage() {
  const error = useRouteError();
  const message =
    error instanceof Error ? error.message : 'Terjadi kesalahan tak terduga. Muat ulang halaman.';

  return (
    <div className='flex min-h-dvh flex-col items-center justify-center gap-3 bg-background p-6 text-center text-foreground'>
      <h1 className='text-2xl font-semibold tracking-tight'>Ada yang rusak</h1>
      <p className='text-muted-foreground max-w-md text-sm'>{message}</p>
      <Button nativeButton={false} render={<Link to='/dashboard/overview' />}>Coba lagi dari dashboard</Button>
    </div>
  );
}
