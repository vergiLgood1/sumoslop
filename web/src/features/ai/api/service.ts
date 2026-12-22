import { apiClient } from '@/lib/api-client';

import type {
  AIModel,
  Attachment,
  AIUsage,
  AIUsagePage,
  AIUsageQuery,
  APIKeyRecord,
  APIKeyWithRaw,
  ChatInput,
  ChatResult,
  WireCompletion
} from './types';

const DEFAULT_LIMIT = 10;

function toChatResult(wire: WireCompletion): ChatResult {
  const choice = wire.choices[0];
  return {
    id: wire.id,
    created: new Date(wire.created * 1000).toISOString(),
    model: wire.model,
    content: choice?.message.content ?? '',
    finish_reason: choice?.finish_reason ?? 'stop',
    prompt_tokens: wire.usage.prompt_tokens,
    completion_tokens: wire.usage.completion_tokens,
    total_tokens: wire.usage.total_tokens,
    cost: wire.cost ?? 0
  };
}

export const aiService = {
  async getModels(): Promise<AIModel[]> {
    const envelope = await apiClient.get<AIModel[]>('/ai/models');
    return envelope.data;
  },

  async getKeys(): Promise<APIKeyRecord[]> {
    const envelope = await apiClient.get<APIKeyRecord[]>('/ai/keys');
    return envelope.data;
  },

  async createKey(name: string): Promise<APIKeyWithRaw> {
    const envelope = await apiClient.post<APIKeyWithRaw>('/ai/keys', { name });
    return envelope.data;
  },

  async rotateKey(id: string): Promise<APIKeyWithRaw> {
    const envelope = await apiClient.post<APIKeyWithRaw>(`/ai/keys/${id}/rotate`);
    return envelope.data;
  },

  async revokeKey(id: string): Promise<APIKeyRecord> {
    const envelope = await apiClient.delete<APIKeyRecord>(`/ai/keys/${id}`);
    return envelope.data;
  },

  async getUsage(query: AIUsageQuery = {}): Promise<AIUsagePage> {
    const page = query.page && query.page > 0 ? query.page : 1;
    const limit = query.limit && query.limit > 0 ? query.limit : DEFAULT_LIMIT;
    const envelope = await apiClient.get<AIUsage[]>('/ai/usage', { page, limit });
    return {
      items: envelope.data,
      total: envelope.total ?? envelope.data.length,
      page,
      limit
    };
  },

  async playgroundChat(input: ChatInput): Promise<ChatResult> {
    const envelope = await apiClient.post<WireCompletion>('/ai/playground/chat', input);
    return toChatResult(envelope.data);
  },

  async uploadAttachment(file: File): Promise<Attachment> {
    const form = new FormData();
    form.append('file', file);
    const envelope = await apiClient.postForm<Attachment>('/ai/attachments', form);
    return envelope.data;
  },

  async deleteAttachment(id: string): Promise<void> {
    await apiClient.delete<{ id: string; deleted: boolean }>(`/ai/attachments/${id}`);
  }
};
