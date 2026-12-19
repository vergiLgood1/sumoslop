import { mutationOptions, queryOptions } from '@tanstack/react-query';

import { containerService } from './service';
import type { ContainerCreateInput } from './types';

export const containerQueries = {
  templates: () =>
    queryOptions({
      queryKey: ['container-templates'] as const,
      queryFn: () => containerService.getTemplates()
    }),
  deployments: () =>
    queryOptions({
      queryKey: ['containers'] as const,
      queryFn: () => containerService.getDeployments(),
      refetchInterval: 5000
    }),
  deployment: (id: string) =>
    queryOptions({
      queryKey: ['containers', id] as const,
      queryFn: () => containerService.getDeployment(id),
      enabled: Boolean(id),
      refetchInterval: 5000
    })
};

export const containerMutations = {
  create: () =>
    mutationOptions({
      mutationFn: (input: ContainerCreateInput) => containerService.createDeployment(input),
      onSuccess: (_data, _variables, _result, context) =>
        context.client.invalidateQueries({ queryKey: ['containers'] })
    }),
  start: () =>
    mutationOptions({
      mutationFn: (id: string) => containerService.startDeployment(id),
      onSuccess: (_data, id, _result, context) =>
        Promise.all([
          context.client.invalidateQueries({ queryKey: ['containers'] }),
          context.client.invalidateQueries({ queryKey: ['containers', id] })
        ])
    }),
  stop: () =>
    mutationOptions({
      mutationFn: (id: string) => containerService.stopDeployment(id),
      onSuccess: (_data, id, _result, context) =>
        Promise.all([
          context.client.invalidateQueries({ queryKey: ['containers'] }),
          context.client.invalidateQueries({ queryKey: ['containers', id] })
        ])
    }),
  restart: () =>
    mutationOptions({
      mutationFn: (id: string) => containerService.restartDeployment(id),
      onSuccess: (_data, id, _result, context) =>
        Promise.all([
          context.client.invalidateQueries({ queryKey: ['containers'] }),
          context.client.invalidateQueries({ queryKey: ['containers', id] })
        ])
    }),
  delete: () =>
    mutationOptions({
      mutationFn: (id: string) => containerService.deleteDeployment(id),
      onSuccess: (_data, id, _result, context) =>
        Promise.all([
          context.client.invalidateQueries({ queryKey: ['containers'] }),
          context.client.invalidateQueries({ queryKey: ['containers', id] })
        ])
    })
};
