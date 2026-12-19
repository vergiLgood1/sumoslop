import { useState } from 'react';

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';

import type { ContainerDeployment } from '../api/types';

export type DeploymentPendingAction = 'start' | 'stop' | 'restart' | 'delete' | null;

export type DeploymentActionsProps = {
  deployment: ContainerDeployment;
  pendingAction?: DeploymentPendingAction;
  onStart: () => void;
  onStop: () => void;
  onRestart: () => void;
  onDelete: () => void;
};

export function DeploymentActions({
  deployment,
  pendingAction,
  onStart,
  onStop,
  onRestart,
  onDelete
}: DeploymentActionsProps) {
  const [confirmOpen, setConfirmOpen] = useState(false);
  const busy = Boolean(pendingAction);
  const name = deployment.name;
  const status = deployment.status;

  if (status === 'creating') {
    return null;
  }

  return (
    <>
      <div className='flex justify-end gap-2'>
        {status === 'stopped' || status === 'failed' ? (
          <Button
            variant='outline'
            size='sm'
            disabled={busy}
            aria-label={`Mulai ${name}`}
            onClick={onStart}
          >
            Mulai
          </Button>
        ) : null}
        {status === 'running' ? (
          <Button
            variant='outline'
            size='sm'
            disabled={busy}
            aria-label={`Hentikan ${name}`}
            onClick={onStop}
          >
            Hentikan
          </Button>
        ) : null}
        {status === 'running' || status === 'stopped' ? (
          <Button
            variant='outline'
            size='sm'
            disabled={busy}
            aria-label={`Restart ${name}`}
            onClick={onRestart}
          >
            Restart
          </Button>
        ) : null}
        <Button
          variant='destructive'
          size='sm'
          disabled={busy}
          aria-label={`Hapus ${name}`}
          onClick={() => setConfirmOpen(true)}
        >
          Hapus
        </Button>
      </div>

      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Hapus container?</AlertDialogTitle>
            <AlertDialogDescription>
              &quot;{name}&quot; dan container runtime-nya akan dihapus permanen.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              variant='destructive'
              disabled={busy}
              onClick={() => {
                onDelete();
                setConfirmOpen(false);
              }}
            >
              Hapus
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
