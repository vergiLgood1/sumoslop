/**
 * Temporary shell for a route whose feature page has not been ported yet. Every one of
 * these is replaced by the feature component in a later task; the route table and the
 * smoke test exist first so nothing is silently missing.
 */
export function PagePlaceholder({ title, note }: { title: string; note?: string }) {
  return (
    <div className='flex flex-1 flex-col gap-2 p-6'>
      <h1 className='text-2xl font-semibold tracking-tight'>{title}</h1>
      <p className='text-muted-foreground text-sm'>
        {note ?? 'Halaman ini menyusul di task berikutnya.'}
      </p>
    </div>
  );
}
