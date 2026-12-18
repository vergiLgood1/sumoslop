import { toast } from 'sonner';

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

export type RawKeyDialogProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  rawKey: string | null;
  keyName?: string;
};

export function RawKeyDialog({ open, onOpenChange, rawKey, keyName }: RawKeyDialogProps) {
  async function copy() {
    if (!rawKey) return;
    try {
      await navigator.clipboard.writeText(rawKey);
      toast.success('API key disalin');
    } catch {
      toast.error('Gagal menyalin API key');
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Simpan API key sekarang</DialogTitle>
          <DialogDescription>
            {keyName ? `Key "${keyName}" hanya ditampilkan sekali.` : 'Key hanya ditampilkan sekali.'}
          </DialogDescription>
        </DialogHeader>

        <Alert variant='destructive'>
          <Icons.warning />
          <AlertDescription>
            Salin dan simpan key ini. Setelah dialog ditutup, key tidak bisa dilihat lagi.
          </AlertDescription>
        </Alert>

        <div className='flex items-center gap-2'>
          <Input
            readOnly
            value={rawKey ?? ''}
            aria-label='API key'
            className='font-mono text-xs'
            onFocus={(event) => event.currentTarget.select()}
          />
          <Button type='button' variant='outline' onClick={() => void copy()}>
            <Icons.page /> Salin
          </Button>
        </div>

        <DialogFooter>
          <Button type='button' onClick={() => onOpenChange(false)}>
            Selesai
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
