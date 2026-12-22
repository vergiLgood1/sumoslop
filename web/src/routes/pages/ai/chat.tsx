import { useMutation, useQuery } from '@tanstack/react-query';

import { aiMutations, aiQueries } from '@/features/ai/api/queries';
import { AIChat } from '@/features/ai/components/ai-chat';

export function AIChatPage() {
  const models = useQuery(aiQueries.models());
  const chat = useMutation(aiMutations.playgroundChat());
  const upload = useMutation(aiMutations.uploadAttachment());
  const remove = useMutation(aiMutations.deleteAttachment());

  return (
    <AIChat
      models={models.data ?? []}
      isLoadingModels={models.isLoading}
      modelsError={models.isError}
      onDeleteAttachment={(id) => remove.mutateAsync(id)}
      onSend={(input) => chat.mutateAsync(input)}
      onUploadAttachment={(file) => upload.mutateAsync(file)}
    />
  );
}
