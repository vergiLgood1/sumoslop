import { apiClient } from '@/lib/api-client';

import type { User, UserFilters, UserPatch, UsersResponse } from './types';

const DEFAULT_LIMIT = 10;

export const usersService = {
  async getUsers(filters: UserFilters = {}): Promise<UsersResponse> {
    const page = filters.page && filters.page > 0 ? filters.page : 1;
    const limit = filters.limit && filters.limit > 0 ? filters.limit : DEFAULT_LIMIT;

    const envelope = await apiClient.get<User[]>('/users', {
      page,
      limit,
      roles: filters.roles,
      search: filters.search,
      sort: filters.sort
    });

    return {
      total_users: envelope.total ?? envelope.data.length,
      offset: (page - 1) * limit,
      limit,
      users: envelope.data
    };
  },

  async updateUser(id: string, patch: UserPatch): Promise<User> {
    const envelope = await apiClient.patch<User>(`/users/${id}`, patch);
    return envelope.data;
  }
};
