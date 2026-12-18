import { useState } from 'react';

import { Icons } from '@/components/icons';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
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

export type CreateKeyDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSubmit: (name: string) => void;
  isPending?: boolean;
  error?: string | null;
};

export function CreateKeyDialog({
  open,
  onOpenChange,
  onSubmit,
  isPending,
  error
}: CreateKeyDialogProps) {
  const [name, setName] = useState('');
  const [validation, setValidation] = useState<string | null>(null);

  function reset() {
    setName('');
    setValidation(null);
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next) reset();
        onOpenChange(next);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Buat API key</DialogTitle>
          <DialogDescription>
            API key hanya ditampilkan sekali setelah dibuat. Simpan di tempat aman.
          </DialogDescription>
        </DialogHeader>

        {error && (
          <Alert variant='destructive'>
            <Icons.info />
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        <form
          className='space-y-4'
          noValidate
          onSubmit={(event) => {
            event.preventDefault();
            const trimmed = name.trim();
            if (!trimmed) {
              setValidation('Nama API key wajib diisi');
              return;
            }
            if ([...trimmed].length > 64) {
              setValidation('Nama maksimal 64 karakter');
              return;
            }
            setValidation(null);
            onSubmit(trimmed);
          }}
        >
          <div className='space-y-1.5'>
            <Label htmlFor='api-key-name'>Nama key</Label>
            <Input
              id='api-key-name'
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder='mis. produksi'
              aria-invalid={Boolean(validation)}
              maxLength={64}
            />
            {validation && <p className='text-destructive text-xs'>{validation}</p>}
          </div>

          <DialogFooter>
            <Button type='button' variant='ghost' onClick={() => onOpenChange(false)}>
              Batal
            </Button>
            <LoadingButton type='submit' loading={isPending}>
              Buat key
            </LoadingButton>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
