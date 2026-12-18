import { QueryClient } from '@tanstack/react-query';
import { describe, expect, it, vi } from 'vitest';

import { aiMutations, aiQueries } from './queries';

describe('aiQueries', () => {
  it('builds query keys under the ai namespace', () => {
    expect(aiQueries.models().queryKey).toEqual(['ai', 'models']);
    expect(aiQueries.keys().queryKey).toEqual(['ai', 'keys']);
    expect(aiQueries.usage({ page: 2, limit: 5 }).queryKey).toEqual([
      'ai',
      'usage',
      { page: 2, limit: 5 }
    ]);
  });
});

describe('aiMutations', () => {
  it('invalidates keys after key mutations', async () => {
    const client = new QueryClient();
    const spy = vi.spyOn(client, 'invalidateQueries').mockResolvedValue();
    const context = { client, meta: undefined };

    await aiMutations.createKey().onSuccess?.(
      {} as never,
      'produksi',
      undefined,
      context
    );
    expect(spy).toHaveBeenCalledWith({ queryKey: ['ai', 'keys'] });

    spy.mockClear();
    await aiMutations.rotateKey().onSuccess?.({} as never, 'id', undefined, context);
    expect(spy).toHaveBeenCalledWith({ queryKey: ['ai', 'keys'] });

    spy.mockClear();
    await aiMutations.revokeKey().onSuccess?.({} as never, 'id', undefined, context);
    expect(spy).toHaveBeenCalledWith({ queryKey: ['ai', 'keys'] });
  });

  it('invalidates usage, wallet, and overview after a playground chat', async () => {
    const client = new QueryClient();
    const spy = vi.spyOn(client, 'invalidateQueries').mockResolvedValue();
    await aiMutations.playgroundChat().onSuccess?.(
      {} as never,
      { model: 'm', messages: [] },
      undefined,
      { client, meta: undefined }
    );
    expect(spy).toHaveBeenCalledWith({ queryKey: ['ai', 'usage'] });
    expect(spy).toHaveBeenCalledWith({ queryKey: ['wallet'] });
    expect(spy).toHaveBeenCalledWith({ queryKey: ['overview'] });
  });
});
