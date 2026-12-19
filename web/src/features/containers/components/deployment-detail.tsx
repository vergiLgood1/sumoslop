import type { ReactNode } from 'react';

import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { formatDateTime } from '@/lib/format';

import type { ContainerDeployment } from '../api/types';

import { ContainerStatusBadge } from './container-status-badge';
import { DeploymentActions, type DeploymentPendingAction } from './deployment-actions';

export type DeploymentDetailProps = {
  deployment: ContainerDeployment;
  pendingAction?: DeploymentPendingAction;
  onStart: () => void;
  onStop: () => void;
  onRestart: () => void;
  onDelete: () => void;
};

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className='space-y-1'>
      <dt className='text-muted-foreground text-xs font-medium uppercase tracking-wide'>{label}</dt>
      <dd className='text-sm'>{children}</dd>
    </div>
  );
}

export function DeploymentDetail({
  deployment,
  pendingAction,
  onStart,
  onStop,
  onRestart,
  onDelete
}: DeploymentDetailProps) {
  return (
    <Card>
      <CardHeader className='flex flex-wrap items-start justify-between gap-4'>
        <div className='space-y-1'>
          <CardTitle className='text-xl'>{deployment.name}</CardTitle>
        </div>
        <DeploymentActions
          deployment={deployment}
          pendingAction={pendingAction}
          onStart={onStart}
          onStop={onStop}
          onRestart={onRestart}
          onDelete={onDelete}
        />
      </CardHeader>
      <CardContent className='space-y-6'>
        <dl className='grid gap-4 sm:grid-cols-2 lg:grid-cols-3'>
          <Field label='Status'>
            <ContainerStatusBadge status={deployment.status} failureCode={deployment.failure_code} />
          </Field>
          <Field label='Template'>
            <span>{deployment.template_display_name}</span>
          </Field>
          <Field label='Image'>
            <span className='font-mono text-xs'>{deployment.image}</span>
          </Field>
          <Field label='Resource'>
            <span className='tabular-nums'>
              {deployment.cpu_millis} mCPU / {deployment.memory_mb} MB
            </span>
          </Field>
          <Field label='Port container'>
            <span className='tabular-nums'>
              {deployment.container_port ? `${deployment.container_port}/TCP` : '-'}
            </span>
          </Field>
          <Field label='Port host'>
            <span className='tabular-nums'>{deployment.host_port ?? '-'}</span>
          </Field>
          <Field label='URL akses'>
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
              <span className='text-muted-foreground'>Tidak ada URL akses</span>
            )}
          </Field>
        </dl>

        <Separator />

        <dl className='grid gap-4 sm:grid-cols-2 lg:grid-cols-4'>
          <Field label='Dibuat'>
            <span>{formatDateTime(deployment.created_at)}</span>
          </Field>
          <Field label='Diperbarui'>
            <span>{formatDateTime(deployment.updated_at)}</span>
          </Field>
          <Field label='Mulai'>
            <span>{deployment.started_at ? formatDateTime(deployment.started_at) : '-'}</span>
          </Field>
          <Field label='Berhenti'>
            <span>{deployment.stopped_at ? formatDateTime(deployment.stopped_at) : '-'}</span>
          </Field>
        </dl>
      </CardContent>
    </Card>
  );
}
