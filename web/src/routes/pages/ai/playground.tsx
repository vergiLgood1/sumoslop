import { useMutation, useQuery } from '@tanstack/react-query';

import PageContainer from '@/components/layout/page-container';
import { aiMutations, aiQueries } from '@/features/ai/api/queries';
import { PlaygroundChat } from '@/features/ai/components/playground-chat';

export function AIPlaygroundPage() {
  const models = useQuery(aiQueries.models());
  const chat = useMutation(aiMutations.playgroundChat());

  return (
    <PageContainer
      pageTitle='Playground'
      pageDescription='Coba model AI memakai saldo wallet, lihat token dan biaya tiap jawaban.'
    >
      <PlaygroundChat
        models={models.data ?? []}
        isLoadingModels={models.isLoading}
        modelsError={models.isError}
        onSend={(input) => chat.mutateAsync(input)}
      />
    </PageContainer>
  );
}
