import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useNavigate, useSearchParams } from 'react-router';
import { toast } from 'sonner';

import PageContainer from '@/components/layout/page-container';
import { containerMutations, containerQueries } from '@/features/containers/api/queries';
import { CreateDeploymentForm } from '@/features/containers/components/create-deployment-form';
import { ApiError } from '@/lib/api-error';

export function ContainerNewPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [searchParams] = useSearchParams();
  const templates = useQuery(containerQueries.templates());

  const create = useMutation({
    ...containerMutations.create(),
    onSuccess: (created) => {
      void queryClient.invalidateQueries({ queryKey: ['containers'] });
      toast.success('Container berhasil dibuat');
      navigate(`/dashboard/containers/${created.id}`);
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal membuat container');
    }
  });

  const error = create.error instanceof ApiError ? create.error.message : null;
  const fieldErrors = create.error instanceof ApiError ? create.error.fields : undefined;

  return (
    <PageContainer
      pageTitle='Deploy Container'
      pageDescription='Pilih template dan atur resource container yang akan dijalankan.'
    >
      <CreateDeploymentForm
        templates={templates.data ?? []}
        defaultTemplateId={searchParams.get('template')}
        isPending={create.isPending}
        error={error}
        fieldErrors={fieldErrors}
        onSubmit={(input) => create.mutate(input)}
      />
    </PageContainer>
  );
}
