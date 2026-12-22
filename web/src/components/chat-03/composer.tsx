'use client';

import {
  IconArrowUp,
  IconLoader2,
} from '@tabler/icons-react';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { cn } from '@/lib/utils';

const easeOut = 'ease-[cubic-bezier(0.23,1,0.32,1)]';
const press = `${easeOut} transition-[scale,background-color] duration-150 active:scale-[0.96] motion-reduce:active:scale-100`;
const swap = `${easeOut} fade-in zoom-in-95 motion-reduce:zoom-in-100 animate-in duration-150`;
const round = 'size-7.5 rounded-full';

type Props = {
  draft: string;
  onDraft: (v: string) => void;
  pending: boolean;
  disabled?: boolean;
  onSend: () => void;
};

export function Composer({
  draft,
  onDraft,
  pending,
  disabled = false,
  onSend,
}: Props) {
  const canSend = draft.trim().length > 0 && !pending && !disabled;

  return (
    <form
      className='mx-auto flex w-full max-w-160 flex-col px-4 pt-3 pb-5'
      onSubmit={(e) => {
        e.preventDefault();
        if (canSend) {
          onSend();
        }
      }}
    >
      <div
        className={cn(
          easeOut,
          'flex flex-col gap-2.5 rounded-3xl border border-border bg-background p-3 shadow-[0_1px_2px_oklch(0_0_0/0.04),0_8px_24px_oklch(0_0_0/0.05)] transition-[box-shadow,border-color] duration-150 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/12'
        )}
      >
        <Textarea
          aria-label='Pesan'
          className='field-sizing-content max-h-48 min-h-0 resize-none rounded-none border-0 bg-transparent px-1.5 py-0.5 text-sm/5 shadow-none focus-visible:ring-0 md:text-sm/5 dark:bg-transparent'
          disabled={pending || disabled}
          maxLength={32000}
          onChange={(e) => onDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
              e.preventDefault();
              e.currentTarget.form?.requestSubmit();
            }
          }}
          placeholder={disabled ? 'Model belum tersedia' : 'Tulis pesan...'}
          rows={1}
          value={draft}
        />
        <div className='flex items-center gap-2'>
          <p className='hidden text-[11px] text-muted-foreground sm:block'>
            Enter untuk kirim · Shift+Enter baris baru
          </p>
          <div className='grow' />
          <Button
            aria-label='Kirim'
            className={cn(
              swap,
              press,
              round,
              !canSend &&
                'bg-muted text-muted-foreground/70 hover:bg-muted disabled:opacity-100'
            )}
            disabled={!canSend}
            size='icon-sm'
            type='submit'
          >
            {pending ? (
              <IconLoader2 className='animate-spin' stroke={2} />
            ) : (
              <IconArrowUp stroke={2.2} />
            )}
          </Button>
        </div>
      </div>
    </form>
  );
}
