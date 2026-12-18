import { useQuery } from '@tanstack/react-query';
import { useSearchParams } from 'react-router';

import PageContainer from '@/components/layout/page-container';
import { aiQueries } from '@/features/ai/api/queries';
import { UsageTable } from '@/features/ai/components/usage-table';

const PAGE_SIZE = 10;

export function AIUsagePage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const page = Math.max(1, Number(searchParams.get('page')) || 1);

  function setPage(next: number) {
    const params = new URLSearchParams(searchParams);
    if (next <= 1) params.delete('page');
    else params.set('page', String(next));
    setSearchParams(params, { replace: true });
  }

  const usage = useQuery(aiQueries.usage({ page, limit: PAGE_SIZE }));

  return (
    <PageContainer
      pageTitle='Usage'
      pageDescription='Riwayat pemakaian token dan biaya AI dari playground dan gateway.'
    >
      <UsageTable
        items={usage.data?.items ?? []}
        total={usage.data?.total ?? 0}
        page={page}
        limit={PAGE_SIZE}
        isLoading={usage.isLoading}
        isError={usage.isError}
        onPageChange={setPage}
      />
    </PageContainer>
  );
}
