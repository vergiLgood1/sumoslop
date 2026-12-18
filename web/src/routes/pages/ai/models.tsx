import { useQuery } from '@tanstack/react-query';

import PageContainer from '@/components/layout/page-container';
import { aiQueries } from '@/features/ai/api/queries';
import { ModelTable } from '@/features/ai/components/model-table';

export function AIModelsPage() {
  const models = useQuery(aiQueries.models());

  return (
    <PageContainer
      pageTitle='Model AI'
      pageDescription='Model yang tersedia lewat gateway OpenAI-compatible, dengan harga per 1M token dalam IDR.'
    >
      <ModelTable
        models={models.data ?? []}
        isLoading={models.isLoading}
        isError={models.isError}
      />
    </PageContainer>
  );
}
