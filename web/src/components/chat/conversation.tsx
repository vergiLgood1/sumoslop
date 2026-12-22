'use client';

import {
  IconChevronDown,
  IconCopy,
  IconFileText,
  IconFileTypePdf,
  IconPencil,
  IconPhoto,
  IconRefresh,
} from '@tabler/icons-react';
import React, { Fragment } from 'react';
import {
  Attachment,
  AttachmentContent,
  AttachmentDescription,
  AttachmentGroup,
  AttachmentMedia,
  AttachmentTitle,
} from '@/components/ui/attachment';
import { Button } from '@/components/ui/button';
import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
} from '@/components/ui/message-scroller';
import type { Attachment as ChatAttachment } from '@/features/ai/api/types';
import { formatIDR } from '@/lib/format';
import { cn } from '@/lib/utils';

export type TurnMeta = {
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost: number;
};

export type Turn = {
  id: string;
  role: 'user' | 'assistant';
  text: string;
  attachments?: ChatAttachment[];
  meta?: TurnMeta;
  streaming?: boolean;
  day?: Thread['group'];
};

export type Thread = {
  id: string;
  title: string;
  preview: string;
  updated: string;
  group: 'today' | 'yesterday' | 'week';
  pinned?: boolean;
  turns: Turn[];
};

const easeOut = 'ease-[cubic-bezier(0.23,1,0.32,1)]';
const press = `${easeOut} transition-[scale,background-color] duration-150 active:scale-[0.96] motion-reduce:active:scale-100`;
const enter = `${easeOut} motion-reduce:slide-in-from-bottom-0 fade-in slide-in-from-bottom-1 animate-in duration-200`;

type Props = {
  thread: Thread | null;
  recent: Thread[];
  busy?: boolean;
  statusMessage?: string;
  onOpen: (id: string) => void;
  onEdit: (turn: Turn) => void;
  onRegenerate: (turnId: string) => void;
};

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function attachmentLabel(attachment: ChatAttachment) {
  const kind =
    attachment.kind === 'image' ? 'Gambar' : attachment.kind === 'pdf' ? 'PDF' : 'Teks';
  return `${kind} · ${formatBytes(attachment.size_bytes)}`;
}

function AttachmentBubble({ attachments }: { attachments: ChatAttachment[] }) {
  return (
    <AttachmentGroup className='mb-2 max-w-full gap-1.5 py-0'>
      {attachments.map((attachment) => (
        <Attachment
          className='min-w-0 bg-background'
          key={attachment.id}
          size='xs'
          state='done'
        >
          <AttachmentMedia>
            {attachment.kind === 'image' ? (
              <IconPhoto stroke={1.8} />
            ) : attachment.kind === 'pdf' ? (
              <IconFileTypePdf stroke={1.8} />
            ) : (
              <IconFileText stroke={1.8} />
            )}
          </AttachmentMedia>
          <AttachmentContent>
            <AttachmentTitle>{attachment.filename}</AttachmentTitle>
            <AttachmentDescription>{attachmentLabel(attachment)}</AttachmentDescription>
          </AttachmentContent>
        </Attachment>
      ))}
    </AttachmentGroup>
  );
}

function copyText(text: string) {
  try {
    void navigator.clipboard?.writeText(text);
  } catch {
    // Clipboard access can be blocked by browser permissions.
  }
}

export function Conversation({
  thread,
  recent,
  busy = false,
  statusMessage,
  onOpen,
  onEdit,
  onRegenerate,
}: Props) {
  if (!thread) {
    return (
      <div className='flex min-h-0 grow items-center justify-center overflow-y-auto px-8'>
        <div className={cn(enter, 'flex w-full max-w-160 flex-col gap-10')}>
          <div className='flex flex-col gap-1.5'>
            <h2 className='font-semibold text-[34px]/10 tracking-[-0.025em]'>
              Mau mulai dari mana?
            </h2>
            <p className='text-[15px]/5.5 text-muted-foreground'>
              Belum ada percakapan. Tanyakan apa saja, atau lanjutkan utas sebelumnya.
            </p>
            <p className='text-muted-foreground text-xs'>
              Prompt dan jawaban tidak disimpan di server. Setiap jawaban memakai saldo wallet.
            </p>
            {statusMessage && (
              <p className='text-muted-foreground text-xs' role='status'>
                {statusMessage}
              </p>
            )}
          </div>
          {recent.length > 0 && (
            <div className='flex flex-col'>
              <p className='pb-1 font-semibold text-[10px] text-muted-foreground/80 uppercase tracking-[0.08em]'>
                Lanjutkan
              </p>
              {recent.map((t) => (
                <button
                  className='-mx-2 flex h-13 items-center gap-3.5 rounded-lg not-last:border-muted not-last:border-b px-2 text-left transition-colors hover:bg-muted/60'
                  key={t.id}
                  onClick={() => onOpen(t.id)}
                  type='button'
                >
                  <span className='flex grow flex-col gap-0.5'>
                    <span className='font-medium text-sm/4.5'>{t.title}</span>
                    <span className='text-muted-foreground text-xs'>{t.preview}</span>
                  </span>
                  <span className='font-mono text-[11px] text-muted-foreground/80'>
                    {t.updated}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>
    );
  }

  const action = (
    label: string,
    icon: React.ReactNode,
    onClick?: () => void,
    disabled = false
  ) => (
    <Button
      aria-label={label}
      className={cn(press, 'size-6.5 rounded-lg text-muted-foreground')}
      disabled={disabled}
      onClick={onClick}
      size='icon-sm'
      variant='ghost'
    >
      {icon}
    </Button>
  );

  return (
    <MessageScrollerProvider autoScroll>
      <MessageScroller className='grow'>
        <MessageScrollerViewport>
          <MessageScrollerContent className='mx-auto w-full max-w-160 gap-4.5 px-4 pt-6 pb-4'>
            {thread.turns.map((turn, i) => {
              const day = turn.day ?? thread.group;
              const prev = thread.turns[i - 1];
              const divider = !prev || (prev.day ?? thread.group) !== day;
              return (
                <Fragment key={turn.id}>
                  {divider && (
                    <div className='flex items-center gap-3'>
                      <div className='h-px grow bg-muted' />
                      <span className='font-medium text-[11px] text-muted-foreground/80'>
                        {
                          {
                            today: 'Hari ini',
                            yesterday: 'Kemarin',
                            week: '7 hari terakhir',
                          }[day]
                        }
                      </span>
                      <div className='h-px grow bg-muted' />
                    </div>
                  )}
                  {turn.role === 'user' ? (
                    <MessageScrollerItem
                      aria-label='Pesan Anda'
                      className='group/turn flex flex-row-reverse items-center gap-2'
                      key={turn.id}
                      messageId={turn.id}
                      role='group'
                    >
                      <div className='max-w-105 rounded-[20px] bg-muted px-4 py-2.5 text-[15px]/5.5 break-words'>
                        {turn.attachments && turn.attachments.length > 0 && (
                          <AttachmentBubble attachments={turn.attachments} />
                        )}
                        {turn.text.trim().length > 0 && (
                          <div className='whitespace-pre-wrap'>{turn.text}</div>
                        )}
                      </div>
                      <div className='flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-focus-within/turn:opacity-100 group-hover/turn:opacity-100'>
                        {action(
                          'Edit pesan',
                          <IconPencil stroke={1.8} />,
                          () => onEdit(turn),
                          busy
                        )}
                        {action('Salin pesan', <IconCopy stroke={1.8} />, () =>
                          copyText(turn.text)
                        )}
                      </div>
                    </MessageScrollerItem>
                  ) : (
                    <MessageScrollerItem
                      aria-label='Jawaban asisten'
                      className={cn(
                        'flex flex-col gap-2.5',
                        turn.streaming && enter
                      )}
                      key={turn.id}
                      messageId={turn.id}
                      role='group'
                    >
                      {turn.streaming ? (
                        <p className='shimmer w-fit font-medium text-[13px] text-primary'>
                          Memproses jawaban…
                        </p>
                      ) : (
                        <>
                          <p className='text-[15px]/6 whitespace-pre-wrap break-words'>
                            {turn.text}
                          </p>
                          {turn.meta && (
                            <p className='text-muted-foreground flex flex-wrap gap-x-2 gap-y-0.5 text-xs'>
                              <span>
                                {turn.meta.total_tokens.toLocaleString('id-ID')} token
                              </span>
                              <span>·</span>
                              <span>Biaya {formatIDR(turn.meta.cost)}</span>
                              <span>
                                ({turn.meta.prompt_tokens.toLocaleString('id-ID')} input /{' '}
                                {turn.meta.completion_tokens.toLocaleString('id-ID')} output)
                              </span>
                            </p>
                          )}
                          <div className='-ml-1.5 flex items-center gap-0.5'>
                            {action('Salin jawaban', <IconCopy stroke={1.8} />, () =>
                              copyText(turn.text)
                            )}
                            {action(
                              'Regenerasi jawaban',
                              <IconRefresh stroke={1.8} />,
                              () => onRegenerate(turn.id),
                              busy
                            )}
                          </div>
                        </>
                      )}
                    </MessageScrollerItem>
                  )}
                </Fragment>
              );
            })}
          </MessageScrollerContent>
        </MessageScrollerViewport>
        <MessageScrollerButton
          className={cn(
            easeOut,
            'bottom-2 h-8 gap-1.5 rounded-full border-border bg-background px-3.5 font-medium text-[13px] shadow-xs transition-[translate,scale,opacity,background-color]'
          )}
          size='sm'
          variant='outline'
        >
          <IconChevronDown className='size-3.5' stroke={2} />
          Ke pesan terbaru
        </MessageScrollerButton>
      </MessageScroller>
    </MessageScrollerProvider>
  );
}
