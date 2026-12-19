import { Badge } from '@/components/ui/badge';

import type { ContainerStatus } from '../api/types';

const STATUS_META: Record<
  ContainerStatus,
  {
    label: string;
    variant: 'default' | 'secondary' | 'destructive' | 'outline';
  }
> = {
  creating: { label: 'Membuat', variant: 'outline' },
  running: { label: 'Berjalan', variant: 'default' },
  stopped: { label: 'Berhenti', variant: 'secondary' },
  failed: { label: 'Gagal', variant: 'destructive' }
};

const FAILURE_LABELS: Record<string, string> = {
  runtime_unavailable: 'Runtime tidak tersedia',
  create_failed: 'Gagal membuat container',
  start_failed: 'Gagal memulai container',
  stop_failed: 'Gagal menghentikan container',
  restart_failed: 'Gagal memulai ulang container',
  runtime_missing: 'Container hilang di runtime',
  container_exited: 'Container berhenti',
  create_interrupted: 'Pembuatan terputus'
};

export function failureCodeLabel(code: string): string {
  return FAILURE_LABELS[code] ?? code;
}

export function ContainerStatusBadge({
  status,
  failureCode
}: {
  status: ContainerStatus;
  failureCode?: string | null;
}) {
  const meta = STATUS_META[status];
  return (
    <div className='flex flex-col items-start gap-1'>
      <Badge variant={meta.variant}>{meta.label}</Badge>
      {failureCode && (
        <span className='text-destructive text-xs'>{failureCodeLabel(failureCode)}</span>
      )}
    </div>
  );
}
