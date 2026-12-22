import { mutationOptions, queryOptions } from '@tanstack/react-query';

import { aiService } from './service';
import type { AIUsageQuery, ChatInput } from './types';

export const aiQueries = {
  all: () => ['ai'] as const,
  models: () =>
    queryOptions({
      queryKey: [...aiQueries.all(), 'models'] as const,
      queryFn: () => aiService.getModels()
    }),
  keys: () =>
    queryOptions({
      queryKey: [...aiQueries.all(), 'keys'] as const,
      queryFn: () => aiService.getKeys()
    }),
  usage: (query: AIUsageQuery) =>
    queryOptions({
      queryKey: [...aiQueries.all(), 'usage', query] as const,
      queryFn: () => aiService.getUsage(query)
    })
};

export const aiMutations = {
  createKey: () =>
    mutationOptions({
      mutationFn: (name: string) => aiService.createKey(name),
      onSuccess: (_data, _variables, _result, context) =>
        context.client.invalidateQueries({ queryKey: ['ai', 'keys'] })
    }),
  rotateKey: () =>
    mutationOptions({
      mutationFn: (id: string) => aiService.rotateKey(id),
      onSuccess: (_data, _variables, _result, context) =>
        context.client.invalidateQueries({ queryKey: ['ai', 'keys'] })
    }),
  revokeKey: () =>
    mutationOptions({
      mutationFn: (id: string) => aiService.revokeKey(id),
      onSuccess: (_data, _variables, _result, context) =>
        context.client.invalidateQueries({ queryKey: ['ai', 'keys'] })
    }),
  playgroundChat: () =>
    mutationOptions({
      mutationFn: (input: ChatInput) => aiService.playgroundChat(input),
      onSuccess: (_data, _variables, _result, context) =>
        Promise.all([
          context.client.invalidateQueries({ queryKey: ['ai', 'usage'] }),
          context.client.invalidateQueries({ queryKey: ['wallet'] }),
          context.client.invalidateQueries({ queryKey: ['overview'] })
        ])
    }),
  uploadAttachment: () =>
    mutationOptions({
      mutationFn: (file: File) => aiService.uploadAttachment(file)
    }),
  deleteAttachment: () =>
    mutationOptions({
      mutationFn: (id: string) => aiService.deleteAttachment(id)
    })
};
