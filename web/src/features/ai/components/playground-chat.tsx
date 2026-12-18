import { useRef, useState, type FormEvent } from 'react';

import { Icons } from '@/components/icons';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { LoadingButton } from '@/components/ui/loading-button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import { ApiError } from '@/lib/api-error';
import { formatIDR } from '@/lib/format';
import { cn } from '@/lib/utils';

import type { AIModel, ChatInput, ChatMessage, ChatResult } from '../api/types';

type MessageMeta = {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost: number;
};

type PlaygroundMessage = {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  meta?: MessageMeta;
};

export type PlaygroundChatProps = {
  models: AIModel[];
  isLoadingModels?: boolean;
  modelsError?: boolean;
  onSend: (input: ChatInput) => Promise<ChatResult>;
};

export function PlaygroundChat({
  models,
  isLoadingModels,
  modelsError,
  onSend
}: PlaygroundChatProps) {
  const activeModels = models.filter((model) => model.is_active);
  const options = activeModels.map((model) => ({
    value: model.id,
    label: model.display_name
  }));

  const [modelId, setModelId] = useState('');
  const selectedModelId = activeModels.some((model) => model.id === modelId)
    ? modelId
    : (activeModels[0]?.id ?? '');
  const selectedModel = activeModels.find((model) => model.id === selectedModelId);

  const [input, setInput] = useState('');
  const [messages, setMessages] = useState<PlaygroundMessage[]>([]);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const nextId = useRef(0);

  function messageId(prefix: string) {
    nextId.current += 1;
    return `${prefix}-${nextId.current}`;
  }

  function newChat() {
    setMessages([]);
    setInput('');
    setError(null);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = input.trim();
    if (!trimmed || !selectedModelId || pending) return;

    const userMessage: PlaygroundMessage = {
      id: messageId('user'),
      role: 'user',
      content: trimmed
    };
    const history: ChatMessage[] = [
      ...messages.map((message) => ({
        role: message.role,
        content: message.content
      })),
      { role: 'user', content: trimmed }
    ];

    setMessages((current) => [...current, userMessage]);
    setInput('');
    setError(null);
    setPending(true);

    try {
      const result = await onSend({ model: selectedModelId, messages: history });
      setMessages((current) => [
        ...current,
        {
          id: messageId('assistant'),
          role: 'assistant',
          content: result.content,
          meta: {
            prompt_tokens: result.prompt_tokens,
            completion_tokens: result.completion_tokens,
            total_tokens: result.total_tokens,
            cost: result.cost
          }
        }
      ]);
    } catch (err) {
      setMessages((current) => current.filter((message) => message.id !== userMessage.id));
      setInput(trimmed);
      setError(err instanceof ApiError ? err.message : 'Gagal mengirim pesan');
    } finally {
      setPending(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <div className='flex flex-wrap items-start justify-between gap-3'>
          <div>
            <CardTitle>Playground</CardTitle>
            <CardDescription>
              Uji model dengan saldo wallet. Prompt dan jawaban tidak disimpan di server.
            </CardDescription>
          </div>
          <Button type='button' variant='outline' disabled={pending} onClick={newChat}>
            <Icons.add /> New Chat
          </Button>
        </div>
      </CardHeader>

      <CardContent className='space-y-4'>
        <div className='space-y-1.5'>
          <Label htmlFor='playground-model'>Model</Label>
          <Select
            items={options}
            value={selectedModelId}
            onValueChange={(value) => setModelId(String(value ?? ''))}
            disabled={isLoadingModels || activeModels.length === 0}
          >
            <SelectTrigger
              id='playground-model'
              className='w-full sm:w-72'
              aria-label='Pilih model'
            >
              <SelectValue placeholder='Pilih model' />
            </SelectTrigger>
            <SelectContent>
              {options.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {isLoadingModels && (
            <p className='text-muted-foreground text-xs'>Memuat model…</p>
          )}
          {!isLoadingModels && modelsError && (
            <p className='text-destructive text-xs'>Gagal memuat model.</p>
          )}
          {selectedModel && (
            <p className='text-muted-foreground text-xs'>
              Context {selectedModel.context_window.toLocaleString('id-ID')} · max output{' '}
              {selectedModel.max_output_tokens.toLocaleString('id-ID')} · input{' '}
              {formatIDR(selectedModel.input_price_per_1m)}/1M · output{' '}
              {formatIDR(selectedModel.output_price_per_1m)}/1M
            </p>
          )}
        </div>

        <div
          role='log'
          aria-live='polite'
          aria-label='Percakapan'
          className='min-h-56 space-y-3 overflow-x-hidden rounded-lg border p-3'
        >
          {messages.length === 0 && (
            <p className='text-muted-foreground py-10 text-center text-sm'>
              {activeModels.length === 0
                ? 'Belum ada model aktif.'
                : 'Mulai percakapan dengan model yang dipilih.'}
            </p>
          )}
          {messages.map((message) => {
            const isUser = message.role === 'user';
            return (
              <div
                key={message.id}
                className={cn('flex', isUser ? 'justify-end' : 'justify-start')}
              >
                <div
                  className={cn(
                    'max-w-[85%] rounded-lg px-3 py-2 text-sm',
                    isUser
                      ? 'bg-primary text-primary-foreground'
                      : 'bg-muted text-foreground'
                  )}
                >
                  <p className='mb-1 text-xs font-medium opacity-70'>
                    {isUser ? 'Anda' : 'Asisten'}
                  </p>
                  <p className='whitespace-pre-wrap break-words'>{message.content}</p>
                  {message.meta && (
                    <p className='text-muted-foreground mt-2 flex flex-wrap gap-x-2 gap-y-0.5 text-xs'>
                      <span>
                        {/* Keep token and cost metadata visible after every reply. */}
                        {message.meta.total_tokens.toLocaleString('id-ID')} token
                      </span>
                      <span>·</span>
                      <span>Biaya {formatIDR(message.meta.cost)}</span>
                      <span>
                        ({message.meta.prompt_tokens.toLocaleString('id-ID')} input /{' '}
                        {message.meta.completion_tokens.toLocaleString('id-ID')} output)
                      </span>
                    </p>
                  )}
                </div>
              </div>
            );
          })}
        </div>

        {error && (
          <Alert variant='destructive'>
            <Icons.info />
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}

        <form className='space-y-2' onSubmit={(event) => void handleSubmit(event)}>
          <Label htmlFor='playground-message'>Pesan</Label>
          <Textarea
            id='playground-message'
            value={input}
            onChange={(event) => setInput(event.target.value)}
            placeholder='Tulis pesan...'
            disabled={pending || activeModels.length === 0}
            maxLength={32000}
            rows={3}
          />
          <div className='flex justify-end'>
            <LoadingButton
              type='submit'
              loading={pending}
              disabled={pending || !input.trim() || !selectedModelId}
            >
              <Icons.send /> Kirim
            </LoadingButton>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
