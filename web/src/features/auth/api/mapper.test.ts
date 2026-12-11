import { describe, expect, it } from 'vitest';

import { toSession, toSessionUser } from './mapper';

describe('auth mapper', () => {
  it('maps snake_case session to camelCase user', () => {
    const payload = toSession({
      user: {
        id: 'u1',
        email: 'a@b.c',
        name: 'Ani',
        role: 'admin',
        status: 'active',
        image_url: 'https://x/y.png'
      },
      plan: 'free',
      permissions: ['admin:all'],
      organization: { id: 'personal-u1', name: 'Personal', slug: 'personal' }
    });

    expect(payload.user.imageUrl).toBe('https://x/y.png');
    expect(payload.user.role).toBe('admin');
    expect(payload.permissions).toEqual(['admin:all']);
    expect(payload.organization?.slug).toBe('personal');
  });

  it('falls back to free for an unknown plan', () => {
    const payload = toSession({
      user: { id: 'u1', email: 'a@b.c', name: 'Ani', role: 'user', status: 'active' },
      plan: 'enterprise',
      permissions: [],
      organization: null
    });

    expect(payload.plan).toBe('free');
    expect(payload.organization).toBeNull();
  });

  it('treats unknown roles and statuses conservatively', () => {
    const user = toSessionUser({
      id: 'u1',
      email: 'a@b.c',
      name: 'Ani',
      role: 'owner' as never,
      status: 'disabled' as never
    });

    expect(user.role).toBe('user');
    expect(user.status).toBe('active');
    expect(user.imageUrl).toBeUndefined();
  });
});
