import { useMutation, useQuery } from '@tanstack/react-query';

import { aiMutations, aiQueries } from '@/features/ai/api/queries';
import { AIChat } from '@/features/ai/components/ai-chat';

export function AIChatPage() {
  const models = useQuery(aiQueries.models());
  const chat = useMutation(aiMutations.playgroundChat());

  return (
    <AIChat
      models={models.data ?? []}
      isLoadingModels={models.isLoading}
      modelsError={models.isError}
      onSend={(input) => chat.mutateAsync(input)}
    />
  );
}
