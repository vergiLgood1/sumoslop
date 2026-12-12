import { z } from 'zod';

import type { UserFilters, UserRole } from '../api/types';

/** Roles the API accepts as a `roles` filter, in display order. */
export const userRoleValues = ['user', 'admin'] as const satisfies readonly UserRole[];

export const userRoleOptions: { value: UserRole; label: string }[] = [
  { value: 'user', label: 'Pengguna' },
  { value: 'admin', label: 'Admin' }
];

const filterSchema = z.object({
  page: z.coerce.number().int().min(1).catch(1),
  limit: z.coerce.number().int().min(1).max(100).catch(10),
  search: z.string().trim().catch(''),
  roles: z.string().catch(''),
  sort: z.string().catch('-created_at')
});

function parseRoles(raw: string): UserRole[] | undefined {
  const roles = new Set<UserRole>();
  for (const value of raw.split(',')) {
    const role = value.trim();
    if ((userRoleValues as readonly string[]).includes(role)) roles.add(role as UserRole);
  }
  return roles.size > 0 ? [...roles] : undefined;
}

/**
 * Reads the users table's filter state out of the URL. Values the API would
 * reject (a bad page, an unknown role) fall back to defaults instead of
 * travelling upstream as a query string.
 */
export function parseUserFilters(params: URLSearchParams): UserFilters {
  const parsed = filterSchema.parse({
    page: params.get('page'),
    limit: params.get('limit'),
    search: params.get('search'),
    roles: params.get('roles') ?? '',
    sort: params.get('sort')
  });

  return {
    page: parsed.page,
    limit: parsed.limit,
    search: parsed.search,
    roles: parseRoles(parsed.roles),
    sort: parsed.sort
  };
}
