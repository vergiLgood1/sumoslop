/** Wire shapes for the console AI Marketplace endpoints. */

export type AIModel = {
  id: string;
  display_name: string;
  description: string;
  context_window: number;
  max_output_tokens: number;
  input_price_per_1m: number;
  output_price_per_1m: number;
  currency: string;
  supports_vision: boolean;
  is_active: boolean;
};

export type APIKeyStatus = 'active' | 'revoked';

export type APIKeyRecord = {
  id: string;
  name: string;
  key_hint: string;
  status: APIKeyStatus;
  created_at: string;
  last_used_at: string | null;
  revoked_at: string | null;
};

/** Only create and rotate responses carry the raw key. */
export type APIKeyWithRaw = APIKeyRecord & {
  key: string;
};

export type AIUsageStatus = 'pending' | 'succeeded' | 'failed';

export type AIUsage = {
  id: string;
  model_id: string;
  channel: 'playground' | 'api';
  api_key_id: string | null;
  status: AIUsageStatus;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost: number;
  failure_code: string | null;
  created_at: string;
  completed_at: string | null;
};

export type AIUsageQuery = {
  page?: number;
  limit?: number;
};

export type AIUsagePage = {
  items: AIUsage[];
  total: number;
  page: number;
  limit: number;
};

export type ChatMessage = {
  role: 'system' | 'user' | 'assistant';
  content: string;
};

export type Attachment = {
  id: string;
  filename: string;
  mime_type: string;
  kind: 'text' | 'pdf' | 'image';
  size_bytes: number;
  expires_at: string;
};

export type ReasoningMode = 'auto' | 'none' | 'low' | 'medium' | 'high';

export type ChatInput = {
  model: string;
  messages: ChatMessage[];
  max_tokens?: number;
  temperature?: number;
  top_p?: number;
  attachments?: string[];
  reasoning_effort?: Exclude<ReasoningMode, 'auto'>;
};

export type ChatResult = {
  id: string;
  created: string;
  model: string;
  content: string;
  finish_reason: string;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost: number;
};

export type WireCompletion = {
  id: string;
  object: string;
  created: number;
  model: string;
  choices: Array<{
    index: number;
    message: { role: string; content: string };
    finish_reason: string;
  }>;
  usage: {
    prompt_tokens: number;
    completion_tokens: number;
    total_tokens: number;
  };
  cost?: number;
};
