import { useQuery } from '@tanstack/react-query';

import PageContainer from '@/components/layout/page-container';
import { containerQueries } from '@/features/containers/api/queries';
import { TemplateGrid } from '@/features/containers/components/template-grid';

export function ContainerTemplatesPage() {
  const templates = useQuery(containerQueries.templates());

  return (
    <PageContainer
      pageTitle='Template Container'
      pageDescription='Pilih template yang akan dijalankan sebagai container.'
    >
      <TemplateGrid
        templates={templates.data ?? []}
        isLoading={templates.isLoading}
        isError={templates.isError}
      />
    </PageContainer>
  );
}
