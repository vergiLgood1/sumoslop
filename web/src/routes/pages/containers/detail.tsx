import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate, useParams } from 'react-router';
import { toast } from 'sonner';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { containerMutations, containerQueries } from '@/features/containers/api/queries';
import { DeploymentDetail } from '@/features/containers/components/deployment-detail';
import type { DeploymentPendingAction } from '@/features/containers/components/deployment-actions';
import { ApiError } from '@/lib/api-error';
import { cn } from '@/lib/utils';

function backLink() {
  return (
    <Link
      to='/dashboard/containers'
      className={cn(buttonVariants({ variant: 'outline' }), 'w-fit')}
    >
      <Icons.chevronLeft />
      Kembali
    </Link>
  );
}

export function ContainerDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const deployment = useQuery(containerQueries.deployment(id));

  const invalidate = (deploymentId: string) => {
    void queryClient.invalidateQueries({ queryKey: ['containers'] });
    void queryClient.invalidateQueries({ queryKey: ['containers', deploymentId] });
  };

  const errorText = (error: unknown, fallback: string) =>
    error instanceof ApiError ? error.message : fallback;

  const start = useMutation({
    ...containerMutations.start(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dimulai');
    },
    onError: (error) => toast.error(errorText(error, 'Gagal memulai container'))
  });
  const stop = useMutation({
    ...containerMutations.stop(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dihentikan');
    },
    onError: (error) => toast.error(errorText(error, 'Gagal menghentikan container'))
  });
  const restart = useMutation({
    ...containerMutations.restart(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dijalankan ulang');
    },
    onError: (error) => toast.error(errorText(error, 'Gagal menjalankan ulang container'))
  });
  const remove = useMutation({
    ...containerMutations.delete(),
    onSuccess: (_data, id) => {
      invalidate(id);
      toast.success('Container dihapus');
      navigate('/dashboard/containers');
    },
    onError: (error) => toast.error(errorText(error, 'Gagal menghapus container'))
  });

  const pendingAction: DeploymentPendingAction = start.isPending
    ? 'start'
    : stop.isPending
      ? 'stop'
      : restart.isPending
        ? 'restart'
        : remove.isPending
          ? 'delete'
          : null;

  const notFound = deployment.error instanceof ApiError && deployment.error.status === 404;

  return (
    <PageContainer
      pageTitle='Detail Container'
      pageDescription='Status, resource, dan akses container.'
      pageHeaderAction={backLink()}
    >
      {deployment.isLoading && (
        <Card>
          <CardContent className='space-y-4 pt-6'>
            <Skeleton className='h-6 w-48' />
            <Skeleton className='h-4 w-32' />
            <Skeleton className='h-24 w-full' />
          </CardContent>
        </Card>
      )}

      {!deployment.isLoading && deployment.isError && (
        <Card>
          <CardContent className='text-muted-foreground py-10 text-center'>
            {notFound ? 'Container tidak ditemukan' : 'Gagal memuat container.'}
          </CardContent>
        </Card>
      )}

      {!deployment.isLoading && deployment.data && (
        <DeploymentDetail
          deployment={deployment.data}
          pendingAction={pendingAction}
          onStart={() => start.mutate(id)}
          onStop={() => stop.mutate(id)}
          onRestart={() => restart.mutate(id)}
          onDelete={() => remove.mutate(id)}
        />
      )}
    </PageContainer>
  );
}
