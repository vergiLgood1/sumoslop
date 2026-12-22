'use client';

import type { Thread } from '@/components/chat/conversation';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Kbd } from '@/components/ui/kbd';
import { cn } from '@/lib/utils';
import {
    IconDots,
    IconPencil,
    IconPin,
    IconPlus,
    IconSearch,
    IconTrash,
    IconX,
} from '@tabler/icons-react';
import { useEffect, useMemo, useState } from 'react';

const groups: { key: Thread['group'] | 'pinned'; label: string }[] = [
  { key: 'pinned', label: 'Disematkan' },
  { key: 'today', label: 'Hari ini' },
  { key: 'yesterday', label: 'Kemarin' },
  { key: 'week', label: '7 hari terakhir' },
];

type Props = {
  threads: Thread[];
  activeId: string | null;
  onSelect: (id: string) => void;
  onNew: () => void;
  onChange: (threads: Thread[]) => void;
  onClose?: () => void;
  className?: string;
};

export function ChatHistory({
  threads,
  activeId,
  onSelect,
  onNew,
  onChange,
  onClose,
  className,
}: Props) {
  const [renameId, setRenameId] = useState<string | null>(null);
  const [name, setName] = useState('');
  const [searchOpen, setSearchOpen] = useState(false);
  const [query, setQuery] = useState('');

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      const typing =
        target instanceof HTMLInputElement ||
        target instanceof HTMLTextAreaElement ||
        Boolean(target?.isContentEditable);
      if (event.key === '/' && !searchOpen && !typing) {
        event.preventDefault();
        setSearchOpen(true);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [searchOpen]);

  const visible = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) {
      return threads;
    }
    return threads.filter((t) => `${t.title} ${t.preview}`.toLowerCase().includes(q));
  }, [query, threads]);

  const commitRename = () => {
    if (renameId && name.trim()) {
      onChange(
        threads.map((t) =>
          t.id === renameId ? { ...t, title: name.trim() } : t
        )
      );
    }
    setRenameId(null);
  };

  return (
    <aside
      className={cn(
        'w-64 shrink-0 flex-col border-r border-sidebar-border bg-sidebar text-sidebar-foreground',
        className
      )}
    >
      <div className='flex flex-col gap-2 px-3 pt-3 pb-1'>
        <div className='flex items-center justify-between gap-2'>
          <span className='text-[10px] font-semibold uppercase tracking-[0.08em] text-muted-foreground/80'>
            Riwayat chat
          </span>
          {onClose && (
            <Button
              aria-label='Tutup riwayat'
              className='size-6 rounded-md text-muted-foreground'
              onClick={onClose}
              size='icon-sm'
              variant='ghost'
            >
              <IconX stroke={2} />
            </Button>
          )}
        </div>
        <Button className='h-8.5 rounded-lg text-[13px]' onClick={onNew}>
          <IconPlus className='size-3.5' stroke={2.2} />
          Percakapan baru
        </Button>
        {searchOpen ? (
          <div className='relative'>
            <IconSearch className='pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground' stroke={2} />
            <input
              aria-label='Cari chat'
              autoFocus
              className='h-8 w-full rounded-lg border border-border bg-background pr-8 pl-8 text-[13px] outline-none transition-colors placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-3 focus-visible:ring-primary/20'
              onChange={(e) => setQuery(e.target.value)}
              placeholder='Cari chat...'
              value={query}
            />
            <button
              aria-label='Tutup pencarian'
              className='absolute top-1/2 right-2 -translate-y-1/2 rounded p-0.5 text-muted-foreground hover:text-foreground'
              onClick={() => {
                setSearchOpen(false);
                setQuery('');
              }}
              type='button'
            >
              <IconX className='size-3.5' stroke={2} />
            </button>
          </div>
        ) : (
          <button
            className='flex h-8 items-center gap-1.75 rounded-lg border border-border pr-1.5 pl-2.5 text-[13px] text-muted-foreground transition-colors hover:bg-muted/60 focus-visible:border-primary focus-visible:outline-none focus-visible:ring-3 focus-visible:ring-primary/20'
            onClick={() => setSearchOpen(true)}
            type='button'
          >
            <IconSearch className='size-3.5' stroke={2} />
            <span className='grow text-left'>Cari chat</span>
            <Kbd className='h-4.5 border border-border bg-sidebar px-1.25 text-[10px]'>
              /
            </Kbd>
          </button>
        )}
      </div>

      <div className='no-scrollbar flex min-h-0 flex-1 flex-col gap-0 overflow-auto px-3 pt-2'>
        {visible.length === 0 && (
          <p className='px-2 py-3 text-[12px] text-muted-foreground'>
            {threads.length === 0
              ? 'Belum ada percakapan.'
              : 'Tidak ada percakapan yang cocok.'}
          </p>
        )}
        {groups.map(({ key, label }) => {
          const list = visible.filter((t) =>
            key === 'pinned' ? t.pinned : !t.pinned && t.group === key
          );
          if (list.length === 0) {
            return null;
          }
          return (
            <div className='pb-2' key={key}>
              <p className='flex h-5 items-center px-2 text-[10px] font-semibold uppercase tracking-[0.08em] text-muted-foreground/80'>
                {label}
              </p>
              <div className='flex flex-col gap-0.5'>
                {list.map((t) => (
                  <div className='group relative' key={t.id}>
                    {renameId === t.id ? (
                      <input
                        aria-label='Nama percakapan'
                        autoFocus
                        className='h-8 w-full rounded-md border border-primary bg-background px-2 text-[13px] outline-none ring-3 ring-primary/20'
                        onBlur={commitRename}
                        onChange={(e) => setName(e.target.value)}
                        onFocus={(e) => e.target.select()}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') {
                            commitRename();
                          }
                          if (e.key === 'Escape') {
                            setRenameId(null);
                          }
                        }}
                        value={name}
                      />
                    ) : (
                      <>
                        <button
                          className={cn(
                            'flex h-8 w-full items-center rounded-md px-2 pr-13 text-left text-[13px] transition-colors',
                            t.id === activeId
                              ? 'bg-sidebar-accent font-medium text-sidebar-accent-foreground'
                              : 'hover:bg-muted/60'
                          )}
                          onClick={() => onSelect(t.id)}
                          type='button'
                        >
                          <span className='truncate'>{t.title}</span>
                        </button>
                        <span className='pointer-events-none absolute top-1/2 right-8 -translate-y-1/2 font-mono text-[11px] text-muted-foreground/80 group-hover:opacity-0 group-focus-within:opacity-0'>
                          {t.pinned ? (
                            <IconPin className='size-3' stroke={1.8} />
                          ) : (
                            t.updated
                          )}
                        </span>
                        <DropdownMenu>
                          <DropdownMenuTrigger
                            render={
                              <button
                                aria-label={`Aksi percakapan ${t.title}`}
                                className='absolute top-1 right-1 flex size-6 items-center justify-center rounded-md text-muted-foreground opacity-0 outline-none transition-opacity hover:bg-muted focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/50 group-focus-within:opacity-100 group-hover:opacity-100 aria-expanded:opacity-100'
                                type='button'
                              />
                            }
                          >
                            <IconDots className='size-3.5' />
                          </DropdownMenuTrigger>
                          <DropdownMenuContent
                            align='start'
                            className='w-48 rounded-xl p-1.5'
                            finalFocus={false}
                            side='bottom'
                            sideOffset={6}
                          >
                            <DropdownMenuGroup className='flex flex-col gap-0.5'>
                              <DropdownMenuItem
                                className='h-8 gap-2.5 rounded-md px-2.5 text-[13px]'
                                onClick={() =>
                                  onChange(
                                    threads.map((x) =>
                                      x.id === t.id
                                        ? { ...x, pinned: !x.pinned }
                                        : x
                                    )
                                  )
                                }
                              >
                                <IconPin stroke={1.8} />
                                {t.pinned ? 'Lepas sematan' : 'Sematkan'}
                              </DropdownMenuItem>
                              <DropdownMenuItem
                                className='h-8 gap-2.5 rounded-md px-2.5 text-[13px]'
                                onClick={() => {
                                  setRenameId(t.id);
                                  setName(t.title);
                                }}
                              >
                                <IconPencil stroke={1.8} />
                                Ganti nama
                              </DropdownMenuItem>
                            </DropdownMenuGroup>
                            <DropdownMenuSeparator className='my-1' />
                            <DropdownMenuItem
                              className='h-8 gap-2.5 rounded-md px-2.5 text-[13px]'
                              onClick={() =>
                                onChange(threads.filter((x) => x.id !== t.id))
                              }
                              variant='destructive'
                            >
                              <IconTrash stroke={1.8} />
                              Hapus
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </>
                    )}
                  </div>
                ))}
              </div>
            </div>
          );
        })}
      </div>

      <p className='border-sidebar-border border-t px-3 py-2 text-[11px] text-muted-foreground'>
        Riwayat hanya ada di tab ini. Server tidak menyimpan prompt atau jawaban.
      </p>
    </aside>
  );
}
