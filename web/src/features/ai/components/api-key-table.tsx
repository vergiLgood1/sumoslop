import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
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
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';
import { formatDateTime } from '@/lib/format';

import type { APIKeyRecord } from '../api/types';

type ConfirmAction = { kind: 'rotate' | 'revoke'; key: APIKeyRecord } | null;

export type ApiKeyTableProps = {
  keys: APIKeyRecord[];
  isLoading?: boolean;
  isError?: boolean;
  pendingId?: string | null;
  onRotate: (id: string) => void;
  onRevoke: (id: string) => void;
};

export function ApiKeyTable({
  keys,
  isLoading,
  isError,
  pendingId,
  onRotate,
  onRevoke
}: ApiKeyTableProps) {
  const [confirm, setConfirm] = useState<ConfirmAction>(null);

  return (
    <div className='space-y-0'>
      <div className='overflow-hidden rounded-lg border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Nama</TableHead>
              <TableHead>Key</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Dibuat</TableHead>
              <TableHead>Terakhir dipakai</TableHead>
              <TableHead className='text-right'>Aksi</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading &&
              Array.from({ length: 3 }).map((_, index) => (
                <TableRow key={`skeleton-${index}`}>
                  <TableCell>
                    <Skeleton className='h-4 w-32' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-36' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-5 w-16' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-28' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-28' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-7 w-24' />
                  </TableCell>
                </TableRow>
              ))}

            {!isLoading && isError && (
              <TableRow>
                <TableCell colSpan={6} className='text-destructive py-10 text-center'>
                  Gagal memuat API key. Coba muat ulang halaman.
                </TableCell>
              </TableRow>
            )}

            {!isLoading && !isError && keys.length === 0 && (
              <TableRow>
                <TableCell colSpan={6} className='text-muted-foreground py-10 text-center'>
                  Belum ada API key. Buat key pertama untuk memakai gateway.
                </TableCell>
              </TableRow>
            )}

            {!isLoading &&
              !isError &&
              keys.map((key) => {
                const revoked = key.status === 'revoked';
                const busy = pendingId === key.id;
                return (
                  <TableRow key={key.id}>
                    <TableCell className='font-medium'>{key.name}</TableCell>
                    <TableCell className='font-mono text-xs'>{key.key_hint}</TableCell>
                    <TableCell>
                      {revoked ? (
                        <Badge variant='secondary'>Dicabut</Badge>
                      ) : (
                        <Badge>Aktif</Badge>
                      )}
                    </TableCell>
                    <TableCell className='text-muted-foreground'>
                      {formatDateTime(key.created_at)}
                    </TableCell>
                    <TableCell className='text-muted-foreground'>
                      {key.last_used_at ? formatDateTime(key.last_used_at) : 'Belum pernah'}
                    </TableCell>
                    <TableCell className='text-right'>
                      {!revoked && (
                        <div className='flex justify-end gap-2'>
                          <Button
                            variant='outline'
                            size='sm'
                            disabled={busy}
                            aria-label={`Putar ${key.name}`}
                            onClick={() => setConfirm({ kind: 'rotate', key })}
                          >
                            Putar
                          </Button>
                          <Button
                            variant='destructive'
                            size='sm'
                            disabled={busy}
                            aria-label={`Cabut ${key.name}`}
                            onClick={() => setConfirm({ kind: 'revoke', key })}
                          >
                            Cabut
                          </Button>
                        </div>
                      )}
                    </TableCell>
                  </TableRow>
                );
              })}
          </TableBody>
        </Table>
      </div>

      <AlertDialog open={Boolean(confirm)} onOpenChange={(open) => !open && setConfirm(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {confirm?.kind === 'rotate' ? 'Putar API key?' : 'Cabut API key?'}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {confirm?.kind === 'rotate'
                ? `"${confirm.key.name}" akan diganti. Key lama langsung tidak berlaku.`
                : confirm
                  ? `"${confirm.key.name}" tidak bisa dipakai lagi setelah dicabut.`
                  : ''}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              variant={confirm?.kind === 'revoke' ? 'destructive' : 'default'}
              onClick={() => {
                if (!confirm) return;
                if (confirm.kind === 'rotate') onRotate(confirm.key.id);
                else onRevoke(confirm.key.id);
                setConfirm(null);
              }}
            >
              {confirm?.kind === 'rotate' ? 'Putar' : 'Cabut'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
