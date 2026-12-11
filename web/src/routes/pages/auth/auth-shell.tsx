import type { ReactNode } from 'react';
import { Link } from 'react-router';

import { Icons } from '@/components/icons';

/** Shared split-screen chrome for sign-in and sign-up. */
export function AuthShell({ title, subtitle, children }: { title: string; subtitle: string; children: ReactNode }) {
  return (
    <div className='grid min-h-dvh lg:grid-cols-2'>
      <div className='bg-sidebar text-sidebar-foreground relative hidden flex-col justify-between p-10 lg:flex'>
        <Link to='/auth/sign-in' className='relative z-10 flex items-center gap-2 text-lg font-medium'>
          <Icons.logo className='size-6' />
          Sumoslop
        </Link>
        <div className='relative z-10 max-w-md space-y-3'>
          <p className='text-2xl font-semibold tracking-tight'>
            Satu akun untuk compute, storage, dan AI.
          </p>
          <p className='text-sidebar-foreground/70 text-sm'>
            Kelola wallet, produk, dan transaksi dari satu dashboard. Replika Sumopod untuk
            keperluan asesmen.
          </p>
        </div>
        <p className='text-sidebar-foreground/50 relative z-10 text-xs'>
          Sumoslop · internship assessment
        </p>
      </div>

      <div className='flex items-center justify-center p-4 sm:p-8'>
        <div className='w-full max-w-sm space-y-6'>
          <div className='space-y-1.5'>
            <h1 className='text-2xl font-semibold tracking-tight'>{title}</h1>
            <p className='text-muted-foreground text-sm'>{subtitle}</p>
          </div>
          {children}
        </div>
      </div>
    </div>
  );
}
