import { Link } from 'react-router';

import { Button } from '@/components/ui/button';

export function NotFoundPage() {
  return (
    <div className='flex min-h-[60vh] flex-1 flex-col items-center justify-center gap-3 p-6 text-center'>
      <p className='text-muted-foreground text-sm font-medium'>404</p>
      <h1 className='text-2xl font-semibold tracking-tight'>Halaman tidak ditemukan</h1>
      <p className='text-muted-foreground max-w-sm text-sm'>
        Alamat ini tidak ada, atau sudah dipindahkan.
      </p>
      <Button nativeButton={false} render={<Link to='/dashboard/overview' />}>Kembali ke dashboard</Button>
    </div>
  );
}
