import { QueryClient } from '@tanstack/react-query';
import { describe, expect, it, vi } from 'vitest';

import { containerMutations, containerQueries } from './queries';

describe('containerQueries', () => {
  it('builds query keys, polling intervals, and enabled flags', () => {
    expect(containerQueries.templates().queryKey).toEqual(['container-templates']);
    expect(containerQueries.deployments().queryKey).toEqual(['containers']);
    expect(containerQueries.deployments().refetchInterval).toBe(5000);
    expect(containerQueries.deployment('c1').queryKey).toEqual(['containers', 'c1']);
    expect(containerQueries.deployment('c1').refetchInterval).toBe(5000);
    expect(containerQueries.deployment('').enabled).toBe(false);
  });
});

describe('containerMutations', () => {
  it('invalidates the deployment list after create', async () => {
    const client = new QueryClient();
    const spy = vi.spyOn(client, 'invalidateQueries').mockResolvedValue();
    const context = { client, meta: undefined };

    await containerMutations.create().onSuccess?.(
      {} as never,
      { name: 'web-saya', template_id: 'nginx' },
      undefined,
      context
    );
    expect(spy).toHaveBeenCalledWith({ queryKey: ['containers'] });
  });

  it('invalidates list and detail after lifecycle mutations', async () => {
    for (const mutation of [
      containerMutations.start(),
      containerMutations.stop(),
      containerMutations.restart()
    ]) {
      const client = new QueryClient();
      const spy = vi.spyOn(client, 'invalidateQueries').mockResolvedValue();
      const context = { client, meta: undefined };

      await mutation.onSuccess?.({} as never, 'c1', undefined, context);
      expect(spy).toHaveBeenCalledWith({ queryKey: ['containers'] });
      expect(spy).toHaveBeenCalledWith({ queryKey: ['containers', 'c1'] });
    }
  });

  it('invalidates list and detail after delete', async () => {
    const client = new QueryClient();
    const spy = vi.spyOn(client, 'invalidateQueries').mockResolvedValue();
    const context = { client, meta: undefined };

    await containerMutations.delete().onSuccess?.({} as never, 'c1', undefined, context);
    expect(spy).toHaveBeenCalledWith({ queryKey: ['containers'] });
    expect(spy).toHaveBeenCalledWith({ queryKey: ['containers', 'c1'] });
  });
});
