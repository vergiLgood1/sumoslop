import PageContainer from '@/components/layout/page-container';
import { PokemonInfo } from '@/features/react-query-demo/components/pokemon-info';
import { reactQueryInfoContent } from '@/features/react-query-demo/info-content';

export function ReactQueryPage() {
  return (
    <PageContainer
      pageTitle='React Query'
      pageDescription='Fetching, caching and error handling with TanStack Query, demoed against the public PokéAPI.'
      infoContent={reactQueryInfoContent}
    >
      <PokemonInfo />
    </PageContainer>
  );
}