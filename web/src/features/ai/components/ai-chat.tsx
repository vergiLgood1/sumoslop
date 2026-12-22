'use client';

import {
  IconAlertCircle,
  IconCheck,
  IconChevronDown,
  IconLayoutSidebar,
  IconPlus,
} from '@tabler/icons-react';
import { useRef, useState } from 'react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Kbd } from '@/components/ui/kbd';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { ChatHistory } from '@/components/chat-03/chat-history';
import { Composer } from '@/components/chat-03/composer';
import {
  Conversation,
  type Thread,
  type Turn,
} from '@/components/chat-03/conversation';
import { useIsMobile } from '@/hooks/use-mobile';
import { ApiError } from '@/lib/api-error';
import { formatIDR } from '@/lib/format';
import { cn } from '@/lib/utils';

import type { AIModel, ChatInput, ChatMessage, ChatResult } from '../api/types';

export type AIChatProps = {
  models: AIModel[];
  isLoadingModels?: boolean;
  modelsError?: boolean;
  onSend: (input: ChatInput) => Promise<ChatResult>;
};

function timeLabel() {
  try {
    return new Intl.DateTimeFormat('id-ID', {
      hour: '2-digit',
      minute: '2-digit',
    }).format(new Date());
  } catch {
    return 'baru';
  }
}

function titleFrom(text: string) {
  const words = text.trim().split(/\s+/).slice(0, 5).join(' ');
  return words.length > 60 ? `${words.slice(0, 57)}…` : words;
}

function compactContext(tokens: number) {
  if (tokens >= 1_000_000) {
    return `${Number((tokens / 1_000_000).toFixed(1))}M`;
  }
  if (tokens >= 1000) {
    return `${Math.round(tokens / 1000)}K`;
  }
  return String(tokens);
}

export function AIChat({
  models,
  isLoadingModels,
  modelsError,
  onSend,
}: AIChatProps) {
  const activeModels = models.filter((model) => model.is_active);
  const [modelId, setModelId] = useState('');
  const selectedModelId = activeModels.some((model) => model.id === modelId)
    ? modelId
    : (activeModels[0]?.id ?? '');
  const selectedModel = activeModels.find((model) => model.id === selectedModelId);

  const [threads, setThreads] = useState<Thread[]>([]);
  const [activeId, setActiveId] = useState<string | null>(null);
  const [draft, setDraft] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [historyOpen, setHistoryOpen] = useState(false);
  const nextId = useRef(0);
  const isMobile = useIsMobile();

  const activeThread = threads.find((thread) => thread.id === activeId) ?? null;
  const pending = activeThread?.turns.some((turn) => turn.streaming) ?? false;

  function makeId(prefix: string) {
    nextId.current += 1;
    return `${prefix}-${nextId.current}`;
  }

  function newChat() {
    setActiveId(null);
    setDraft('');
    setError(null);
  }

  function openThread(id: string) {
    setActiveId(id);
    setError(null);
  }

  function changeThreads(next: Thread[]) {
    setThreads(next);
    if (activeId && !next.some((thread) => thread.id === activeId)) {
      setActiveId(null);
    }
  }

  function editTurn(turn: Turn) {
    if (!activeThread || pending) return;
    const index = activeThread.turns.findIndex((item) => item.id === turn.id);
    if (index < 0) return;
    const before = activeThread.turns.slice(0, index);
    setThreads((current) =>
      current.flatMap((thread) => {
        if (thread.id !== activeThread.id) return [thread];
        return before.length === 0 ? [] : [{ ...thread, turns: before }];
      })
    );
    if (before.length === 0) {
      setActiveId(null);
    }
    setDraft(turn.text);
    setError(null);
  }

  async function regenerateTurn(turnId: string) {
    if (!activeThread || pending || !selectedModelId) return;
    const index = activeThread.turns.findIndex((turn) => turn.id === turnId);
    if (index <= 0) return;
    const target = activeThread.turns[index];
    if (target.role !== 'assistant') return;
    const before = activeThread.turns.slice(0, index);
    const messages: ChatMessage[] = before.map((turn) => ({
      role: turn.role,
      content: turn.text,
    }));
    if (messages.length === 0 || messages[messages.length - 1]?.role !== 'user') {
      return;
    }
    const replacement: Turn = {
      ...target,
      text: '',
      streaming: true,
      meta: undefined,
    };
    setThreads((current) =>
      current.map((thread) =>
        thread.id === activeThread.id
          ? { ...thread, turns: [...before, replacement] }
          : thread
      )
    );
    setError(null);
    try {
      const result = await onSend({ model: selectedModelId, messages });
      setThreads((current) =>
        current.map((thread) =>
          thread.id === activeThread.id
            ? {
                ...thread,
                turns: thread.turns.map((turn) =>
                  turn.id === replacement.id ? answerTurn(turn, result) : turn
                ),
              }
            : thread
        )
      );
    } catch (err) {
      setThreads((current) =>
        current.map((thread) =>
          thread.id === activeThread.id
            ? { ...thread, turns: [...before, target] }
            : thread
        )
      );
      setError(
        err instanceof ApiError ? err.message : 'Gagal mengirim pesan'
      );
    }
  }

  function answerTurn(turn: Turn, result: ChatResult): Turn {
    return {
      ...turn,
      text: result.content,
      streaming: false,
      meta: {
        prompt_tokens: result.prompt_tokens,
        completion_tokens: result.completion_tokens,
        total_tokens: result.total_tokens,
        cost: result.cost,
      },
    };
  }

  async function handleSend() {
    const trimmed = draft.trim();
    if (!trimmed || !selectedModelId || pending) return;

    const existing = threads.find((thread) => thread.id === activeId);
    const threadId = existing?.id ?? makeId('thread');
    const userId = makeId('user');
    const assistantId = makeId('assistant');
    const userTurn: Turn = {
      id: userId,
      role: 'user',
      text: trimmed,
      day: 'today',
    };
    const assistantTurn: Turn = {
      id: assistantId,
      role: 'assistant',
      text: '',
      streaming: true,
      day: 'today',
    };
    const messages: ChatMessage[] = [
      ...(existing?.turns ?? [])
        .filter((turn) => !turn.streaming)
        .map((turn) => ({ role: turn.role, content: turn.text })),
      { role: 'user', content: trimmed },
    ];
    const updated = timeLabel();
    const previousPreview = existing?.preview;

    setThreads((current) => {
      if (current.some((thread) => thread.id === threadId)) {
        return current.map((thread) =>
          thread.id === threadId
            ? {
                ...thread,
                preview: trimmed.slice(0, 80),
                updated,
                group: 'today',
                turns: [...thread.turns, userTurn, assistantTurn],
              }
            : thread
        );
      }
      return [
        {
          id: threadId,
          title: titleFrom(trimmed),
          preview: trimmed.slice(0, 80),
          updated,
          group: 'today',
          turns: [userTurn, assistantTurn],
        },
        ...current,
      ];
    });
    setActiveId(threadId);
    setDraft('');
    setError(null);

    try {
      const result = await onSend({ model: selectedModelId, messages });
      setThreads((current) =>
        current.map((thread) =>
          thread.id === threadId
            ? {
                ...thread,
                turns: thread.turns.map((turn) =>
                  turn.id === assistantId ? answerTurn(turn, result) : turn
                ),
              }
            : thread
        )
      );
    } catch (err) {
      setThreads((current) =>
        current.flatMap((thread) => {
          if (thread.id !== threadId) return [thread];
          const turns = thread.turns.filter(
            (turn) => turn.id !== userId && turn.id !== assistantId
          );
          return turns.length === 0
            ? []
            : [
                {
                  ...thread,
                  preview: existing ? (previousPreview ?? thread.preview) : thread.preview,
                  turns,
                },
              ];
        })
      );
      if (!existing) {
        setActiveId(null);
      }
      setDraft(trimmed);
      setError(
        err instanceof ApiError ? err.message : 'Gagal mengirim pesan'
      );
    }
  }

  const statusMessage = isLoadingModels
    ? 'Memuat model…'
    : modelsError
      ? 'Gagal memuat model.'
      : activeModels.length === 0
        ? 'Belum ada model aktif.'
        : undefined;
  const modelLabel = selectedModel?.display_name ?? statusMessage ?? 'Pilih model';

  return (
    <div className='relative flex min-h-0 flex-1 overflow-hidden bg-background'>
      {!isMobile && (
        <ChatHistory
          activeId={activeId}
          className='flex'
          onChange={changeThreads}
          onNew={newChat}
          onSelect={openThread}
          threads={threads}
        />
      )}

      <section className='flex min-h-0 min-w-0 flex-1 flex-col'>
        <h1 className='sr-only'>Chat AI</h1>
        <header className='flex h-13 shrink-0 items-center gap-2.5 border-b px-4'>
          {isMobile && (
            <Button
              aria-label='Buka riwayat chat'
              className='size-7.5 rounded-lg text-muted-foreground'
              onClick={() => setHistoryOpen(true)}
              size='icon-sm'
              variant='ghost'
            >
              <IconLayoutSidebar className='size-4' stroke={1.8} />
            </Button>
          )}
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  aria-label='Pilih model'
                  className='h-8 max-w-64 gap-1.5 rounded-lg px-2.5 text-[13px]'
                  disabled={activeModels.length === 0}
                  variant='secondary'
                />
              }
            >
              <span className='truncate'>{modelLabel}</span>
              <IconChevronDown className='size-3 shrink-0 text-muted-foreground' stroke={2} />
            </DropdownMenuTrigger>
            <DropdownMenuContent
              align='start'
              className='w-75 rounded-xl p-1.5'
              sideOffset={6}
            >
              <DropdownMenuGroup className='flex flex-col gap-0.5'>
                {activeModels.map((model) => (
                  <DropdownMenuItem
                    className={cn(
                      'gap-2.5 rounded-md px-2.5 py-2',
                      model.id === selectedModelId && 'bg-muted'
                    )}
                    key={model.id}
                    onClick={() => setModelId(model.id)}
                  >
                    <span className='flex min-w-0 grow flex-col gap-0.5'>
                      <span className='flex items-center gap-1.5 font-medium text-[13px]/4'>
                        {model.display_name}
                      </span>
                      <span className='truncate text-[11px]/3.5 text-muted-foreground'>
                        {formatIDR(model.input_price_per_1m)}/1M input ·{' '}
                        {formatIDR(model.output_price_per_1m)}/1M output
                      </span>
                    </span>
                    {model.id === selectedModelId && (
                      <IconCheck className='size-3.5' stroke={2.2} />
                    )}
                    <Kbd className='h-4.5 border border-border bg-background px-1.5 font-mono text-[10px]'>
                      {compactContext(model.context_window)}
                    </Kbd>
                  </DropdownMenuItem>
                ))}
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
          <div className='grow' />
          {isMobile && (
            <Button
              aria-label='Percakapan baru'
              className='size-7.5 rounded-lg text-muted-foreground'
              onClick={newChat}
              size='icon-sm'
              variant='ghost'
            >
              <IconPlus className='size-4' stroke={1.8} />
            </Button>
          )}
        </header>

        <Conversation
          busy={pending}
          onEdit={editTurn}
          onOpen={openThread}
          onRegenerate={(turnId) => void regenerateTurn(turnId)}
          recent={threads.slice(0, 3)}
          statusMessage={statusMessage}
          thread={activeThread}
        />

        {error && (
          <div className='mx-auto w-full max-w-160 px-4 pt-2'>
            <Alert variant='destructive'>
              <IconAlertCircle />
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          </div>
        )}

        <Composer
          disabled={activeModels.length === 0}
          draft={draft}
          onDraft={setDraft}
          onSend={() => void handleSend()}
          pending={pending}
        />
      </section>

      <Sheet onOpenChange={setHistoryOpen} open={historyOpen}>
        <SheetContent
          className='w-80 max-w-[85vw] gap-0 p-0'
          showCloseButton={false}
          side='left'
        >
          <SheetHeader className='sr-only'>
            <SheetTitle>Riwayat chat</SheetTitle>
            <SheetDescription>Percakapan di tab ini.</SheetDescription>
          </SheetHeader>
          <ChatHistory
            activeId={activeId}
            className='flex w-full border-r-0'
            onChange={changeThreads}
            onClose={() => setHistoryOpen(false)}
            onNew={() => {
              newChat();
              setHistoryOpen(false);
            }}
            onSelect={(id) => {
              openThread(id);
              setHistoryOpen(false);
            }}
            threads={threads}
          />
        </SheetContent>
      </Sheet>
    </div>
  );
}
