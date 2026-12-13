import { Icons } from '@/components/icons';

/** Shown while a route's chunk downloads; the shell itself never waits. */
export function PageFallback() {
  return (
    <div
      role='status'
      aria-label='Memuat halaman'
      className='text-muted-foreground flex h-full min-h-40 items-center justify-center p-8'
    >
      <Icons.spinner className='size-6 animate-spin' />
    </div>
  );
}
