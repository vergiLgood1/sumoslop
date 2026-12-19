import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link } from 'react-router';
import { toast } from 'sonner';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { buttonVariants } from '@/components/ui/button';
import { containerMutations, containerQueries } from '@/features/containers/api/queries';
import {
  DeploymentTable,
  type DeploymentTableProps
} from '@/features/containers/components/deployment-table';
import { ApiError } from '@/lib/api-error';
import { cn } from '@/lib/utils';

const FALLBACK_ERROR = 'Gagal menjalankan aksi container';

function errorMessage(error: unknown, fallback = FALLBACK_ERROR) {
  return error instanceof ApiError ? error.message : fallback;
}

export function DeploymentsPage() {
  const queryClient = useQueryClient();
  const deployments = useQuery(containerQueries.deployments());

  const invalidate = (id: string) => {
    void queryClient.invalidateQueries({ queryKey: ['containers'] });
    void queryClient.invalidateQueries({ queryKey: ['containers', id] });
  };

  const start = useMutation({
    ...containerMutations.start(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dimulai');
    },
    onError: (error) => toast.error(errorMessage(error, 'Gagal memulai container'))
  });
  const stop = useMutation({
    ...containerMutations.stop(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dihentikan');
    },
    onError: (error) => toast.error(errorMessage(error, 'Gagal menghentikan container'))
  });
  const restart = useMutation({
    ...containerMutations.restart(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dijalankan ulang');
    },
    onError: (error) => toast.error(errorMessage(error, 'Gagal menjalankan ulang container'))
  });
  const remove = useMutation({
    ...containerMutations.delete(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dihapus');
    },
    onError: (error) => toast.error(errorMessage(error, 'Gagal menghapus container'))
  });

  const pending: DeploymentTableProps['pending'] = start.isPending
    ? { id: start.variables ?? '', action: 'start' }
    : stop.isPending
      ? { id: stop.variables ?? '', action: 'stop' }
      : restart.isPending
        ? { id: restart.variables ?? '', action: 'restart' }
        : remove.isPending
          ? { id: remove.variables ?? '', action: 'delete' }
          : null;

  return (
    <PageContainer
      pageTitle='Container'
      pageDescription='Kelola container dari template aktif. Status diperbarui otomatis setiap 5 detik.'
      pageHeaderAction={
        <Link to='/dashboard/containers/new' className={cn(buttonVariants())}>
          <Icons.add />
          Deploy container
        </Link>
      }
    >
      <DeploymentTable
        items={deployments.data ?? []}
        isLoading={deployments.isLoading}
        isError={deployments.isError}
        pending={pending}
        onStart={(id) => start.mutate(id)}
        onStop={(id) => stop.mutate(id)}
        onRestart={(id) => restart.mutate(id)}
        onDelete={(id) => remove.mutate(id)}
      />
    </PageContainer>
  );
}
