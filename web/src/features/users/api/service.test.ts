import { afterEach, describe, expect, it, vi } from 'vitest';

import { usersService } from './service';

const user = {
  id: 'uuid-1',
  first_name: 'Ani',
  last_name: 'Rahma',
  email: 'ani@example.com',
  phone: '',
  role: 'user',
  status: 'active',
  image_url: null,
  created_at: '2026-12-12T00:00:00Z',
  updated_at: '2026-12-12T00:00:00Z'
};

function mockFetch(payload: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => payload
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('usersService', () => {
  it('maps users and keeps uuid ids', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', total: 1, data: [user] });

    const res = await usersService.getUsers({ page: 2, limit: 10, roles: ['user', 'admin'] });

    expect(res.users[0].id).toBe('uuid-1');
    expect(res.total_users).toBe(1);
    expect(res.offset).toBe(10);
    expect(res.limit).toBe(10);

    const [url] = fetchMock.mock.calls[0];
    expect(url).toContain('page=2');
    expect(url).toContain('roles=user%2Cadmin');
  });

  it('sends only the changed field when updating', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: { ...user, role: 'admin' } });

    const updated = await usersService.updateUser('uuid-1', { role: 'admin' });

    expect(updated.role).toBe('admin');
    const [url, init] = fetchMock.mock.calls[0];
    expect(String(url)).toContain('/users/uuid-1');
    expect(init.method).toBe('PATCH');
    expect(JSON.parse(init.body)).toEqual({ role: 'admin' });
  });

  it('surfaces a 409 reason so the page can toast it', async () => {
    mockFetch(
      { success: false, time: 't', message: 'tidak bisa menangguhkan akun sendiri' },
      409
    );

    await expect(
      usersService.updateUser('uuid-1', { status: 'suspended' })
    ).rejects.toMatchObject({
      status: 409,
      message: 'tidak bisa menangguhkan akun sendiri'
    });
  });
});
