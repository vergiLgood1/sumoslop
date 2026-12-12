import { describe, expect, it } from 'vitest';

import { parseUserFilters } from './user-filters';

describe('parseUserFilters', () => {
  it('reads page, search, roles and sort from url params', () => {
    const params = new URLSearchParams({
      page: '3',
      search: '  ani  ',
      roles: 'admin,user',
      sort: 'email'
    });

    expect(parseUserFilters(params)).toEqual({
      page: 3,
      limit: 10,
      search: 'ani',
      roles: ['admin', 'user'],
      sort: 'email'
    });
  });

  it('falls back to defaults when params are absent or unusable', () => {
    expect(parseUserFilters(new URLSearchParams(''))).toEqual({
      page: 1,
      limit: 10,
      search: '',
      roles: undefined,
      sort: '-created_at'
    });
    expect(parseUserFilters(new URLSearchParams('page=0&limit=abc')).page).toBe(1);
    expect(parseUserFilters(new URLSearchParams('page=0&limit=abc')).limit).toBe(10);
  });

  it('drops role values the API does not accept', () => {
    const filters = parseUserFilters(new URLSearchParams('roles=admin,hacker,root'));

    // An unknown role must never reach the API as a filter value.
    expect(filters.roles).toEqual(['admin']);
    expect(parseUserFilters(new URLSearchParams('roles=hacker')).roles).toBeUndefined();
  });
});
