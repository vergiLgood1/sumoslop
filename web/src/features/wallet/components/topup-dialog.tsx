import { useForm } from '@tanstack/react-form';
import { z } from 'zod';

import { Icons } from '@/components/icons';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button, buttonVariants } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { LoadingButton } from '@/components/ui/loading-button';
import { formatIDR } from '@/lib/format';
import { cn } from '@/lib/utils';

import type { Topup } from '../api/types';

/** Bounds mirror payment.Service so the dialog refuses what the API would reject. */
export const MIN_TOPUP = 10000;
export const MAX_TOPUP = 100000000;
export const TOPUP_PRESETS = [50000, 100000, 250000, 500000];

const amountSchema = z.object({
  amount: z
    .number({ message: 'Nominal wajib berupa angka' })
    .int('Nominal harus bilangan bulat')
    .min(MIN_TOPUP, `Nominal minimal ${formatIDR(MIN_TOPUP)}`)
    .max(MAX_TOPUP, `Nominal maksimal ${formatIDR(MAX_TOPUP)}`)
});

const statusCopy: Record<Topup['status'], string> = {
  pending: 'Menunggu pembayaran',
  paid: 'Pembayaran diterima',
  expired: 'Pembayaran kedaluwarsa',
  failed: 'Pembayaran gagal'
};

/** Standard-schema issues arrive as objects; a zod message is what we want to show. */
function firstError(errors: unknown[] | undefined): string | null {
  for (const error of errors ?? []) {
    if (typeof error === 'string' && error) return error;
    const message = (error as { message?: string } | null)?.message;
    if (message) return message;
  }
  return null;
}

export type TopupDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSubmit: (amount: number) => void;
  isPending?: boolean;
  topup?: Topup | null;
  error?: string | null;
};

export function TopupDialog({
  open,
  onOpenChange,
  onSubmit,
  isPending,
  topup,
  error
}: TopupDialogProps) {
  const form = useForm({
    defaultValues: { amount: MIN_TOPUP },
    validators: { onSubmit: amountSchema },
    onSubmit: ({ value }) => {
      onSubmit(value.amount);
    }
  });

  const settled = topup && topup.status !== 'pending';

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) form.reset();
        onOpenChange(next);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Top up saldo</DialogTitle>
          <DialogDescription>
            Saldo masuk otomatis setelah pembayaran di halaman sandbox dikonfirmasi.
          </DialogDescription>
        </DialogHeader>

        {error && (
          <Alert variant='destructive'>
            <Icons.info />
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        {topup ? (
          <div className='space-y-3'>
            <p className='text-sm font-medium'>{statusCopy[topup.status]}</p>
            <p className='text-muted-foreground text-sm'>
              {formatIDR(topup.amount)} · {topup.id}
            </p>
            {topup.status === 'pending' && (
              // A plain anchor, not <Button render={<a>}>: Button forces role="button"
              // and this element navigates, so it must stay a link to screen readers.
              <a
                href={topup.payment_url}
                target='_blank'
                rel='noreferrer'
                className={cn(buttonVariants({ variant: 'outline' }), 'w-fit')}
              >
                <Icons.externalLink /> Buka halaman pembayaran
              </a>
            )}
          </div>
        ) : (
          <form
            id='topup-form'
            className='space-y-4'
            noValidate
            onSubmit={(event) => {
              event.preventDefault();
              event.stopPropagation();
              void form.handleSubmit();
            }}
          >
            <div className='flex flex-wrap gap-2'>
              {TOPUP_PRESETS.map((preset) => (
                <Button
                  key={preset}
                  type='button'
                  variant='outline'
                  size='sm'
                  onClick={() => form.setFieldValue('amount', preset)}
                >
                  {formatIDR(preset)}
                </Button>
              ))}
            </div>

            <form.Field name='amount'>
              {(field) => {
                const message = firstError(field.state.meta.errors);
                return (
                  <div className='space-y-1.5'>
                    <Label htmlFor='topup-amount'>Nominal (IDR)</Label>
                    <Input
                      id='topup-amount'
                      type='number'
                      min={MIN_TOPUP}
                      max={MAX_TOPUP}
                      step={1000}
                      value={field.state.value}
                      onBlur={field.handleBlur}
                      onChange={(event) => field.handleChange(Number(event.target.value))}
                      aria-invalid={Boolean(message)}
                    />
                    <p className='text-muted-foreground text-xs'>
                      Minimal {formatIDR(MIN_TOPUP)} per top up.
                    </p>
                    {message && <p className='text-destructive text-xs'>{message}</p>}
                  </div>
                );
              }}
            </form.Field>

            <DialogFooter>
              <Button type='button' variant='ghost' onClick={() => onOpenChange(false)}>
                Batal
              </Button>
              <LoadingButton type='submit' loading={isPending} disabled={Boolean(settled)}>
                Lanjutkan
              </LoadingButton>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
