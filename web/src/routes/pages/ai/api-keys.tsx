import { useMutation, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { toast } from 'sonner';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Button } from '@/components/ui/button';
import { aiMutations, aiQueries } from '@/features/ai/api/queries';
import type { APIKeyWithRaw } from '@/features/ai/api/types';
import { ApiKeyTable } from '@/features/ai/components/api-key-table';
import { CreateKeyDialog } from '@/features/ai/components/create-key-dialog';
import { RawKeyDialog } from '@/features/ai/components/raw-key-dialog';
import { ApiError } from '@/lib/api-error';

export function AIKeysPage() {
  const keys = useQuery(aiQueries.keys());
  const [createOpen, setCreateOpen] = useState(false);
  const [rawKey, setRawKey] = useState<APIKeyWithRaw | null>(null);

  const create = useMutation({
    ...aiMutations.createKey(),
    onSuccess: (created) => {
      setCreateOpen(false);
      setRawKey(created);
      toast.success('API key dibuat');
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal membuat API key');
    }
  });

  const rotate = useMutation({
    ...aiMutations.rotateKey(),
    onSuccess: (rotated) => {
      setRawKey(rotated);
      toast.success('API key diputar');
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal memutar API key');
    }
  });

  const revoke = useMutation({
    ...aiMutations.revokeKey(),
    onSuccess: () => toast.success('API key dicabut'),
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal mencabut API key');
    }
  });

  const pendingId = rotate.isPending
    ? (rotate.variables ?? null)
    : revoke.isPending
      ? (revoke.variables ?? null)
      : null;

  return (
    <PageContainer
      pageTitle='API Keys'
      pageDescription='Kelola key untuk gateway OpenAI-compatible. Raw key hanya tampil sekali saat dibuat atau diputar.'
      pageHeaderAction={
        <Button onClick={() => setCreateOpen(true)}>
          <Icons.add /> Buat key
        </Button>
      }
    >
      <ApiKeyTable
        keys={keys.data ?? []}
        isLoading={keys.isLoading}
        isError={keys.isError}
        pendingId={pendingId}
        onRotate={(id) => rotate.mutate(id)}
        onRevoke={(id) => revoke.mutate(id)}
      />

      <CreateKeyDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onSubmit={(name) => create.mutate(name)}
        isPending={create.isPending}
        error={create.error instanceof ApiError ? create.error.message : null}
      />

      <RawKeyDialog
        open={Boolean(rawKey)}
        onOpenChange={(open) => {
          if (!open) setRawKey(null);
        }}
        rawKey={rawKey?.key ?? null}
        keyName={rawKey?.name}
      />
    </PageContainer>
  );
}
