import { mutationOptions, queryOptions } from '@tanstack/react-query';

import { usersService } from './service';
import type { UserFilters, UserPatch } from './types';

export const userQueries = {
  all: () => ['users'] as const,
  list: (filters: UserFilters) =>
    queryOptions({
      queryKey: [...userQueries.all(), 'list', filters] as const,
      queryFn: () => usersService.getUsers(filters)
    })
};

export const userMutations = {
  update: () =>
    mutationOptions({
      mutationFn: ({ id, patch }: { id: string; patch: UserPatch }) =>
        usersService.updateUser(id, patch)
    })
};
