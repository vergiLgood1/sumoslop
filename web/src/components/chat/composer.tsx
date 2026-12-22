'use client';

import {
  IconArrowUp,
  IconCheck,
  IconChevronDown,
  IconFileText,
  IconFileTypePdf,
  IconLoader2,
  IconPaperclip,
  IconPhoto,
  IconX,
} from '@tabler/icons-react';
import { useRef } from 'react';

import {
  Attachment,
  AttachmentAction,
  AttachmentActions,
  AttachmentContent,
  AttachmentDescription,
  AttachmentGroup,
  AttachmentMedia,
  AttachmentTitle,
} from '@/components/ui/attachment';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Kbd } from '@/components/ui/kbd';
import { Textarea } from '@/components/ui/textarea';
import type {
  AIModel,
  Attachment as UploadedAttachment,
  ReasoningMode,
} from '@/features/ai/api/types';
import { formatIDR } from '@/lib/format';
import { cn } from '@/lib/utils';

export type DraftAttachment = {
  localId: string;
  filename: string;
  mime_type: string;
  kind: UploadedAttachment['kind'];
  size_bytes: number;
  status: 'uploading' | 'done' | 'error';
  error?: string;
  attachment?: UploadedAttachment;
  previewUrl?: string;
};

const MODE_OPTIONS: { value: ReasoningMode; label: string }[] = [
  { value: 'auto', label: 'Auto' },
  { value: 'none', label: 'Tanpa berpikir' },
  { value: 'low', label: 'Low' },
  { value: 'medium', label: 'Medium' },
  { value: 'high', label: 'High' },
];

const easeOut = 'ease-[cubic-bezier(0.23,1,0.32,1)]';
const press = `${easeOut} transition-[scale,background-color] duration-150 active:scale-[0.96] motion-reduce:active:scale-100`;
const swap = `${easeOut} fade-in zoom-in-95 motion-reduce:zoom-in-100 animate-in duration-150`;
const round = 'size-7.5 rounded-full';

type Props = {
  draft: string;
  onDraft: (v: string) => void;
  pending: boolean;
  disabled?: boolean;
  onSend: () => void;
  models: AIModel[];
  selectedModelId: string;
  onModelChange: (id: string) => void;
  mode: ReasoningMode;
  onModeChange: (mode: ReasoningMode) => void;
  attachments: DraftAttachment[];
  attachmentNotice?: string | null;
  onAddFiles: (files: File[]) => void;
  onRemoveAttachment: (localId: string) => void;
};

function compactContext(tokens: number) {
  if (tokens >= 1_000_000) {
    return `${Number((tokens / 1_000_000).toFixed(1))}M`;
  }
  if (tokens >= 1000) {
    return `${Math.round(tokens / 1000)}K`;
  }
  return String(tokens);
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function kindLabel(kind: UploadedAttachment['kind']) {
  if (kind === 'image') return 'Gambar';
  if (kind === 'pdf') return 'PDF';
  return 'Teks';
}

function AttachmentIcon({ kind }: { kind: UploadedAttachment['kind'] }) {
  if (kind === 'image') return <IconPhoto stroke={1.8} />;
  if (kind === 'pdf') return <IconFileTypePdf stroke={1.8} />;
  return <IconFileText stroke={1.8} />;
}

export function Composer({
  draft,
  onDraft,
  pending,
  disabled = false,
  onSend,
  models,
  selectedModelId,
  onModelChange,
  mode,
  onModeChange,
  attachments,
  attachmentNotice,
  onAddFiles,
  onRemoveAttachment,
}: Props) {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const selectedModel = models.find((model) => model.id === selectedModelId);
  const modelLabel = selectedModel?.display_name ?? 'Pilih model';
  const modeLabel = MODE_OPTIONS.find((option) => option.value === mode)?.label ?? 'Auto';
  const hasUploading = attachments.some((item) => item.status === 'uploading');
  const hasError = attachments.some((item) => item.status === 'error');
  const readyCount = attachments.filter(
    (item) => item.status === 'done' && item.attachment
  ).length;
  const hasBlockedImage =
    attachments.some((item) => item.kind === 'image') &&
    Boolean(selectedModel && !selectedModel.supports_vision);
  const canSend =
    (draft.trim().length > 0 || readyCount > 0) &&
    !pending &&
    !disabled &&
    !hasUploading &&
    !hasError &&
    !hasBlockedImage;

  return (
    <form
      className='mx-auto flex w-full max-w-160 flex-col px-4 pt-3 pb-5'
      onSubmit={(e) => {
        e.preventDefault();
        if (canSend) {
          onSend();
        }
      }}
    >
      <div
        className={cn(
          easeOut,
          'flex flex-col gap-2.5 rounded-3xl border border-border bg-background p-3 shadow-[0_1px_2px_oklch(0_0_0/0.04),0_8px_24px_oklch(0_0_0/0.05)] transition-[box-shadow,border-color] duration-150 focus-within:border-primary focus-within:ring-4 focus-within:ring-primary/12'
        )}
      >
        {attachments.length > 0 && (
          <AttachmentGroup className='gap-2 px-0.5 py-0'>
            {attachments.map((item) => {
              const state =
                item.status === 'uploading'
                  ? 'uploading'
                  : item.status === 'error'
                    ? 'error'
                    : 'done';
              const description =
                item.status === 'uploading'
                  ? 'Mengunggah…'
                  : item.status === 'error'
                    ? (item.error ?? 'Gagal mengunggah')
                    : `${kindLabel(item.kind)} · ${formatBytes(item.size_bytes)}`;
              return (
                <Attachment
                  className='min-w-0 bg-background'
                  key={item.localId}
                  size='sm'
                  state={state}
                >
                  <AttachmentMedia variant={item.kind === 'image' && item.previewUrl ? 'image' : 'icon'}>
                    {item.kind === 'image' && item.previewUrl ? (
                      <img alt={`Pratinjau ${item.filename}`} src={item.previewUrl} />
                    ) : (
                      <AttachmentIcon kind={item.kind} />
                    )}
                  </AttachmentMedia>
                  <AttachmentContent>
                    <AttachmentTitle>{item.filename}</AttachmentTitle>
                    <AttachmentDescription>{description}</AttachmentDescription>
                  </AttachmentContent>
                  <AttachmentActions>
                    <AttachmentAction
                      aria-label={`Hapus lampiran ${item.filename}`}
                      disabled={pending || disabled}
                      onClick={() => onRemoveAttachment(item.localId)}
                      type='button'
                    >
                      <IconX stroke={2} />
                    </AttachmentAction>
                  </AttachmentActions>
                </Attachment>
              );
            })}
          </AttachmentGroup>
        )}
        {attachmentNotice && (
          <p className='px-0.5 text-xs text-destructive' role='alert'>
            {attachmentNotice}
          </p>
        )}
        <Textarea
          aria-label='Pesan'
          className='field-sizing-content max-h-48 min-h-0 resize-none rounded-none border-0 bg-transparent px-1.5 py-0.5 text-sm/5 shadow-none focus-visible:ring-0 md:text-sm/5 dark:bg-transparent'
          disabled={pending || disabled}
          maxLength={32000}
          onChange={(e) => onDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
              e.preventDefault();
              e.currentTarget.form?.requestSubmit();
            }
          }}
          placeholder={disabled ? 'Model belum tersedia' : 'Tulis pesan...'}
          rows={1}
          value={draft}
        />
        <div className='flex items-center gap-1.5'>
          <input
            aria-label='Pilih file lampiran'
            className='sr-only'
            disabled={pending || disabled}
            multiple
            onChange={(e) => {
              const files = Array.from(e.target.files ?? []);
              e.target.value = '';
              if (files.length > 0) {
                onAddFiles(files);
              }
            }}
            ref={fileInputRef}
            type='file'
          />
          <Button
            aria-label='Lampirkan file'
            className='size-7.5 rounded-lg text-muted-foreground'
            disabled={pending || disabled}
            onClick={() => fileInputRef.current?.click()}
            size='icon-sm'
            type='button'
            variant='ghost'
          >
            <IconPaperclip stroke={1.8} />
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  aria-label='Pilih model'
                  className='h-7.5 max-w-48 gap-1 rounded-lg px-2 text-xs text-muted-foreground'
                  disabled={models.length === 0 || pending || disabled}
                  type='button'
                  variant='ghost'
                />
              }
            >
              <span className='truncate'>{modelLabel}</span>
              <IconChevronDown className='size-3 shrink-0' stroke={2} />
            </DropdownMenuTrigger>
            <DropdownMenuContent
              align='start'
              className='w-75 rounded-xl p-1.5'
              side='top'
              sideOffset={6}
            >
              <DropdownMenuGroup className='flex flex-col gap-0.5'>
                {models.map((model) => (
                  <DropdownMenuItem
                    className={cn(
                      'gap-2.5 rounded-md px-2.5 py-2',
                      model.id === selectedModelId && 'bg-muted'
                    )}
                    key={model.id}
                    onClick={() => onModelChange(model.id)}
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
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  aria-label='Mode AI'
                  className='h-7.5 gap-1 rounded-lg px-2 text-xs text-muted-foreground'
                  disabled={pending || disabled}
                  type='button'
                  variant='ghost'
                />
              }
            >
              <span>{modeLabel}</span>
              <IconChevronDown className='size-3 shrink-0' stroke={2} />
            </DropdownMenuTrigger>
            <DropdownMenuContent
              align='start'
              className='w-45 rounded-xl p-1.5'
              side='top'
              sideOffset={6}
            >
              <DropdownMenuGroup className='flex flex-col gap-0.5'>
                {MODE_OPTIONS.map((option) => (
                  <DropdownMenuItem
                    className={cn(
                      'justify-between gap-2 rounded-md px-2.5 py-1.5 text-[13px]',
                      option.value === mode && 'bg-muted'
                    )}
                    key={option.value}
                    onClick={() => onModeChange(option.value)}
                  >
                    <span>{option.label}</span>
                    {option.value === mode && (
                      <IconCheck className='size-3.5' stroke={2.2} />
                    )}
                  </DropdownMenuItem>
                ))}
              </DropdownMenuGroup>
            </DropdownMenuContent>
          </DropdownMenu>
          <p className='hidden text-[11px] text-muted-foreground lg:block'>
            Enter untuk kirim · Shift+Enter baris baru
          </p>
          <div className='grow' />
          <Button
            aria-label='Kirim'
            className={cn(
              swap,
              press,
              round,
              !canSend &&
                'bg-muted text-muted-foreground/70 hover:bg-muted disabled:opacity-100'
            )}
            disabled={!canSend}
            size='icon-sm'
            type='submit'
          >
            {pending ? (
              <IconLoader2 className='animate-spin' stroke={2} />
            ) : (
              <IconArrowUp stroke={2.2} />
            )}
          </Button>
        </div>
      </div>
    </form>
  );
}
