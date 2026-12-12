import { afterEach, describe, expect, it, vi } from 'vitest';

import { settingsService } from './service';

const user = {
  id: 'u1',
  email: 'ani@example.com',
  name: 'Ani Rahma',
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
    json: async () => {
      if (payload === null) throw new Error('no body');
      return payload;
    }
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('settingsService', () => {
  it('patches only the profile fields it was given', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: { ...user, name: 'Ani S.' } });

    const updated = await settingsService.updateProfile({ name: 'Ani S.' });

    expect(updated.name).toBe('Ani S.');
    const [url, init] = fetchMock.mock.calls[0];
    expect(String(url)).toContain('/me');
    expect(init.method).toBe('PATCH');
    expect(JSON.parse(init.body)).toEqual({ name: 'Ani S.' });
  });

  it('surfaces the field errors the API returns for a bad avatar URL', async () => {
    mockFetch(
      {
        success: false,
        time: 't',
        message: 'validasi gagal',
        errors: { image_url: 'harus URL http atau https' }
      },
      422
    );

    await expect(
      settingsService.updateProfile({ image_url: 'ftp://files.example.com/a.png' })
    ).rejects.toMatchObject({
      status: 422,
      fields: { image_url: 'harus URL http atau https' }
    });
  });

  it('changes the password and accepts the empty 204 body', async () => {
    const fetchMock = mockFetch(null, 204);

    await expect(
      settingsService.changePassword({ old_password: 'lama-sekali-12', new_password: 'baru-sekali-34' })
    ).resolves.toBeUndefined();

    const [url, init] = fetchMock.mock.calls[0];
    expect(String(url)).toContain('/me/password');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body)).toEqual({
      old_password: 'lama-sekali-12',
      new_password: 'baru-sekali-34'
    });
  });

  it('reports a wrong current password as an error the form can show', async () => {
    mockFetch({ success: false, time: 't', message: 'kata sandi lama tidak cocok' }, 400);

    await expect(
      settingsService.changePassword({ old_password: 'salah', new_password: 'baru-sekali-34' })
    ).rejects.toMatchObject({ status: 400, message: 'kata sandi lama tidak cocok' });
  });
});
