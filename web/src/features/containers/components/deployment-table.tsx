import { Link } from 'react-router';

import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';

import type { ContainerDeployment } from '../api/types';

import { ContainerStatusBadge } from './container-status-badge';
import { DeploymentActions, type DeploymentPendingAction } from './deployment-actions';

export type DeploymentTableProps = {
  items: ContainerDeployment[];
  isLoading?: boolean;
  isError?: boolean;
  pending?: { id: string; action: Exclude<DeploymentPendingAction, null> } | null;
  onStart: (id: string) => void;
  onStop: (id: string) => void;
  onRestart: (id: string) => void;
  onDelete: (id: string) => void;
};

export function DeploymentTable({
  items,
  isLoading,
  isError,
  pending,
  onStart,
  onStop,
  onRestart,
  onDelete
}: DeploymentTableProps) {
  return (
    <div className='overflow-hidden rounded-lg border'>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Nama</TableHead>
            <TableHead>Template</TableHead>
            <TableHead>Status</TableHead>
            <TableHead>Resource</TableHead>
            <TableHead>Akses</TableHead>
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
                  <Skeleton className='h-4 w-40' />
                  <Skeleton className='mt-2 h-3 w-28' />
                </TableCell>
                <TableCell>
                  <Skeleton className='h-5 w-16' />
                </TableCell>
                <TableCell>
                  <Skeleton className='h-4 w-32' />
                </TableCell>
                <TableCell>
                  <Skeleton className='h-4 w-40' />
                </TableCell>
                <TableCell>
                  <Skeleton className='ml-auto h-7 w-40' />
                </TableCell>
              </TableRow>
            ))}

          {!isLoading && isError && (
            <TableRow>
              <TableCell colSpan={6} className='text-destructive py-10 text-center'>
                Gagal memuat container. Coba muat ulang halaman.
              </TableCell>
            </TableRow>
          )}

          {!isLoading && !isError && items.length === 0 && (
            <TableRow>
              <TableCell colSpan={6} className='text-muted-foreground py-10 text-center'>
                Belum ada container
              </TableCell>
            </TableRow>
          )}

          {!isLoading &&
            !isError &&
            items.map((deployment) => (
              <TableRow key={deployment.id}>
                <TableCell className='font-medium'>
                  <Link
                    to={`/dashboard/containers/${deployment.id}`}
                    className='hover:underline'
                  >
                    {deployment.name}
                  </Link>
                </TableCell>
                <TableCell>
                  <p>{deployment.template_display_name}</p>
                  <p className='text-muted-foreground font-mono text-xs'>{deployment.image}</p>
                </TableCell>
                <TableCell>
                  <ContainerStatusBadge
                    status={deployment.status}
                    failureCode={deployment.failure_code}
                  />
                </TableCell>
                <TableCell className='tabular-nums'>
                  {deployment.cpu_millis} mCPU / {deployment.memory_mb} MB
                </TableCell>
                <TableCell>
                  {deployment.access_url ? (
                    <a
                      href={deployment.access_url}
                      target='_blank'
                      rel='noreferrer'
                      className='text-primary font-mono text-xs hover:underline'
                    >
                      {deployment.access_url}
                    </a>
                  ) : (
                    '-'
                  )}
                </TableCell>
                <TableCell className='text-right'>
                  <DeploymentActions
                    deployment={deployment}
                    pendingAction={pending?.id === deployment.id ? pending.action : null}
                    onStart={() => onStart(deployment.id)}
                    onStop={() => onStop(deployment.id)}
                    onRestart={() => onRestart(deployment.id)}
                    onDelete={() => onDelete(deployment.id)}
                  />
                </TableCell>
              </TableRow>
            ))}
        </TableBody>
      </Table>
    </div>
  );
}
