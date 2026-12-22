'use client';

import { ChatHistory } from '@/components/chat/chat-history';
import { Composer, type DraftAttachment } from '@/components/chat/composer';
import {
  Conversation,
  type Thread,
  type Turn,
} from '@/components/chat/conversation';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { useIsMobile } from '@/hooks/use-mobile';
import { ApiError } from '@/lib/api-error';
import {
  IconAlertCircle,
  IconLayoutSidebar,
  IconPlus,
} from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';

import type {
  AIModel,
  Attachment,
  ChatInput,
  ChatMessage,
  ChatResult,
  ReasoningMode,
} from '../api/types';

export type AIChatProps = {
  models: AIModel[];
  isLoadingModels?: boolean;
  modelsError?: boolean;
  onSend: (input: ChatInput) => Promise<ChatResult>;
  onUploadAttachment: (file: File) => Promise<Attachment>;
  onDeleteAttachment: (id: string) => Promise<void>;
};

const MAX_ATTACHMENTS = 3;
const MAX_ATTACHMENT_BYTES = 5 * 1024 * 1024;
const VISION_WARNING = 'Model ini tidak mendukung gambar.';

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

function detectDraftKind(file: File): Attachment['kind'] {
  if (
    file.type.startsWith('image/') ||
    /\.(png|jpe?g|webp|gif)$/i.test(file.name)
  ) {
    return 'image';
  }
  if (file.type === 'application/pdf' || /\.pdf$/i.test(file.name)) {
    return 'pdf';
  }
  return 'text';
}

function guessMimeType(file: File, kind: Attachment['kind']) {
  if (file.type) return file.type;
  if (kind === 'pdf') return 'application/pdf';
  if (kind === 'image') return 'image/*';
  return 'text/plain';
}

function createPreviewUrl(file: File, kind: Attachment['kind']) {
  if (kind !== 'image') return undefined;
  try {
    if (typeof URL.createObjectURL === 'function') {
      return URL.createObjectURL(file);
    }
  } catch {
    // Object URLs are optional in constrained environments.
  }
  return undefined;
}

function revokePreviewUrl(url?: string) {
  if (!url) return;
  try {
    if (typeof URL.revokeObjectURL === 'function') {
      URL.revokeObjectURL(url);
    }
  } catch {
    // Ignore revoke failures so the UI can still drop the chip.
  }
}

function attachmentErrorMessage(error: unknown, fallback: string) {
  if (error instanceof ApiError) {
    return (
      error.fields?.attachments ??
      error.fields?.file ??
      error.fields?.reasoning_effort ??
      error.message
    );
  }
  return fallback;
}

export function AIChat({
  models,
  isLoadingModels,
  modelsError,
  onSend,
  onUploadAttachment,
  onDeleteAttachment,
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
  const [mode, setMode] = useState<ReasoningMode>('auto');
  const [attachments, setAttachments] = useState<DraftAttachment[]>([]);
  const [localNotice, setLocalNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [historyOpen, setHistoryOpen] = useState(false);
  const nextId = useRef(0);
  const removedUploads = useRef(new Set<string>());
  const attachmentsRef = useRef(attachments);
  attachmentsRef.current = attachments;
  const isMobile = useIsMobile();

  useEffect(
    () => () => {
      for (const item of attachmentsRef.current) {
        revokePreviewUrl(item.previewUrl);
      }
    },
    []
  );

  const activeThread = threads.find((thread) => thread.id === activeId) ?? null;
  const pending = activeThread?.turns.some((turn) => turn.streaming) ?? false;
  const hasImageAttachment = attachments.some((item) => item.kind === 'image');
  const derivedVisionWarning =
    hasImageAttachment && selectedModel && !selectedModel.supports_vision
      ? VISION_WARNING
      : null;
  const attachmentNotice = derivedVisionWarning ?? localNotice;

  function makeId(prefix: string) {
    nextId.current += 1;
    return `${prefix}-${nextId.current}`;
  }

  function revokeDraftAttachments(items: DraftAttachment[]) {
    for (const item of items) {
      if (item.status === 'uploading') {
        removedUploads.current.add(item.localId);
      }
      revokePreviewUrl(item.previewUrl);
    }
  }

  function clearDraftAttachments() {
    revokeDraftAttachments(attachments);
    setAttachments([]);
    setLocalNotice(null);
  }

  function newChat() {
    setActiveId(null);
    setDraft('');
    setError(null);
    revokeDraftAttachments(attachments);
    setAttachments([]);
    setLocalNotice(null);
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

  function handleModelChange(id: string) {
    setModelId(id);
    const next = activeModels.find((model) => model.id === id);
    if (next?.supports_vision) {
      setLocalNotice((current) => (current === VISION_WARNING ? null : current));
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
    revokeDraftAttachments(attachments);
    setAttachments(
      (turn.attachments ?? []).map((attachment) => ({
        localId: `edit-${attachment.id}`,
        filename: attachment.filename,
        mime_type: attachment.mime_type,
        kind: attachment.kind,
        size_bytes: attachment.size_bytes,
        status: 'done' as const,
        attachment,
      }))
    );
    setDraft(turn.text);
    setLocalNotice(null);
    setError(null);
  }

  function buildInput(
    model: string,
    messages: ChatMessage[],
    attachmentIds: string[]
  ): ChatInput {
    const input: ChatInput = { model, messages };
    if (attachmentIds.length > 0) {
      input.attachments = attachmentIds;
    }
    if (mode !== 'auto') {
      input.reasoning_effort = mode;
    }
    return input;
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
    const lastUser = [...before].reverse().find((turn) => turn.role === 'user');
    const attachmentIds = (lastUser?.attachments ?? []).map((item) => item.id);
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
      const result = await onSend(buildInput(selectedModelId, messages, attachmentIds));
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
      setError(attachmentErrorMessage(err, 'Gagal mengirim pesan'));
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

  function uploadFile(file: File, draftItem: DraftAttachment) {
    void onUploadAttachment(file)
      .then((uploaded) => {
        if (removedUploads.current.has(draftItem.localId)) {
          removedUploads.current.delete(draftItem.localId);
          onDeleteAttachment(uploaded.id).catch(() => {});
          return;
        }
        setAttachments((current) =>
          current.map((item) =>
            item.localId === draftItem.localId
              ? {
                  ...item,
                  filename: uploaded.filename,
                  mime_type: uploaded.mime_type,
                  kind: uploaded.kind,
                  size_bytes: uploaded.size_bytes,
                  status: 'done' as const,
                  attachment: uploaded,
                  error: undefined,
                }
              : item
          )
        );
      })
      .catch((err) => {
        if (removedUploads.current.has(draftItem.localId)) {
          removedUploads.current.delete(draftItem.localId);
          return;
        }
        const message = attachmentErrorMessage(err, 'Gagal mengunggah lampiran');
        setAttachments((current) =>
          current.map((item) =>
            item.localId === draftItem.localId
              ? { ...item, status: 'error' as const, error: message }
              : item
          )
        );
      });
  }

  function handleAddFiles(files: File[]) {
    if (files.length === 0) return;
    let notice: string | null = null;
    let slots = MAX_ATTACHMENTS - attachments.length;
    for (const file of files) {
      if (slots <= 0) {
        notice = 'Maksimal 3 lampiran per pesan.';
        break;
      }
      if (file.size > MAX_ATTACHMENT_BYTES) {
        notice = 'Ukuran file maksimal 5 MB.';
        continue;
      }
      const kind = detectDraftKind(file);
      if (kind === 'image' && selectedModel && !selectedModel.supports_vision) {
        notice = VISION_WARNING;
        continue;
      }
      slots -= 1;
      const draftItem: DraftAttachment = {
        localId: makeId('att'),
        filename: file.name,
        mime_type: guessMimeType(file, kind),
        kind,
        size_bytes: file.size,
        status: 'uploading',
        previewUrl: createPreviewUrl(file, kind),
      };
      setAttachments((current) => [...current, draftItem]);
      uploadFile(file, draftItem);
    }
    setLocalNotice(notice);
  }

  function handleRemoveAttachment(localId: string) {
    const target = attachments.find((item) => item.localId === localId);
    if (!target) return;
    if (target.status === 'uploading') {
      removedUploads.current.add(localId);
    }
    revokePreviewUrl(target.previewUrl);
    setAttachments((current) =>
      current.filter((item) => item.localId !== localId)
    );
    if (target.status === 'done' && target.attachment) {
      const attachmentId = target.attachment.id;
      onDeleteAttachment(attachmentId).catch((err) => {
        setError(attachmentErrorMessage(err, 'Gagal menghapus lampiran'));
      });
    }
  }

  async function handleSend() {
    if (!selectedModelId || pending) return;
    const trimmed = draft.trim();
    const hasUploading = attachments.some((item) => item.status === 'uploading');
    const hasError = attachments.some((item) => item.status === 'error');
    const ready = attachments.flatMap((item) =>
      item.status === 'done' && item.attachment ? [item.attachment] : []
    );
    if (
      attachments.some((item) => item.kind === 'image') &&
      selectedModel &&
      !selectedModel.supports_vision
    ) {
      setLocalNotice(VISION_WARNING);
      return;
    }
    if (hasUploading || hasError) return;
    if (!trimmed && ready.length === 0) return;

    const existing = threads.find((thread) => thread.id === activeId);
    const threadId = existing?.id ?? makeId('thread');
    const userId = makeId('user');
    const assistantId = makeId('assistant');
    const userTurn: Turn = {
      id: userId,
      role: 'user',
      text: trimmed,
      day: 'today',
      ...(ready.length > 0 ? { attachments: ready } : {}),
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
    const titleSource = trimmed || ready[0]?.filename || 'Lampiran';
    const previewText = trimmed.slice(0, 80) || ready[0]?.filename || '';
    const updated = timeLabel();
    const previousPreview = existing?.preview;

    setThreads((current) => {
      if (current.some((thread) => thread.id === threadId)) {
        return current.map((thread) =>
          thread.id === threadId
            ? {
                ...thread,
                preview: previewText,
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
          title: titleFrom(titleSource),
          preview: previewText,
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
      const result = await onSend(
        buildInput(
          selectedModelId,
          messages,
          ready.map((item) => item.id)
        )
      );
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
      clearDraftAttachments();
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
      setError(attachmentErrorMessage(err, 'Gagal mengirim pesan'));
    }
  }

  const statusMessage = isLoadingModels
    ? 'Memuat model…'
    : modelsError
      ? 'Gagal memuat model.'
      : activeModels.length === 0
        ? 'Belum ada model aktif.'
        : undefined;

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
        {isMobile && (
          <header className='flex h-13 shrink-0 items-center gap-2.5 border-b px-4'>
            <Button
              aria-label='Buka riwayat chat'
              className='size-7.5 rounded-lg text-muted-foreground'
              onClick={() => setHistoryOpen(true)}
              size='icon-sm'
              variant='ghost'
            >
              <IconLayoutSidebar className='size-4' stroke={1.8} />
            </Button>
            <div className='grow' />
            <Button
              aria-label='Percakapan baru'
              className='size-7.5 rounded-lg text-muted-foreground'
              onClick={newChat}
              size='icon-sm'
              variant='ghost'
            >
              <IconPlus className='size-4' stroke={1.8} />
            </Button>
          </header>
        )}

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
          attachmentNotice={attachmentNotice}
          attachments={attachments}
          disabled={activeModels.length === 0}
          draft={draft}
          mode={mode}
          models={activeModels}
          onAddFiles={handleAddFiles}
          onDraft={setDraft}
          onModeChange={setMode}
          onModelChange={handleModelChange}
          onRemoveAttachment={handleRemoveAttachment}
          onSend={() => void handleSend()}
          pending={pending}
          selectedModelId={selectedModelId}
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
