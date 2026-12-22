import { afterEach, describe, expect, it, vi } from 'vitest';

import { apiClient } from './api-client';
import { ApiError } from './api-error';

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
  apiClient.onUnauthorized(null);
});

describe('apiClient', () => {
  it('parses the envelope and total', async () => {
    mockFetch({ success: true, time: 't', total: 3, data: [{ id: 1 }] });

    const res = await apiClient.get<{ id: number }[]>('/products');

    expect(res.total).toBe(3);
    expect(res.data).toHaveLength(1);
  });

  it('sends the session cookie and skips empty query values', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: [] });

    await apiClient.get('/products', {
      page: 2,
      search: '',
      categories: ['compute', 'storage'],
      sort: undefined,
      deleted: null
    });

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/v1/products?page=2&categories=compute%2Cstorage');
    expect(init.credentials).toBe('include');
    expect(init.headers).toBeUndefined();
  });

  it('serialises the body as JSON on writes', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: { id: 't1' } }, 201);

    await apiClient.post('/topups', { amount: 50000 });

    const [, init] = fetchMock.mock.calls[0];
    expect(init.method).toBe('POST');
    expect(init.headers).toEqual({ 'Content-Type': 'application/json' });
    expect(init.body).toBe('{"amount":50000}');
  });

  it('posts multipart FormData without a manual content-type', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: { id: 'att-1' } }, 201);

    const form = new FormData();
    form.append('file', new File(['halo'], 'catatan.txt', { type: 'text/plain' }));
    const res = await apiClient.postForm<{ id: string }>('/ai/attachments', form);

    expect(res.data).toEqual({ id: 'att-1' });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/v1/ai/attachments');
    expect(init.method).toBe('POST');
    expect(init.credentials).toBe('include');
    expect(init.headers).toBeUndefined();
    expect(init.body).toBe(form);
    expect((init.body as FormData).get('file')).toBeInstanceOf(File);
  });

  it('maps validation fields and counts postForm toward the 401 batch', async () => {
    const fetchMock = mockFetch(
      {
        success: false,
        time: 't',
        message: 'data tidak valid',
        errors: { code: 'invalid_request', file: 'ukuran file maksimal 5 MB' }
      },
      422
    );
    await expect(apiClient.postForm('/ai/attachments', new FormData())).rejects.toMatchObject({
      status: 422,
      message: 'data tidak valid',
      fields: { file: 'ukuran file maksimal 5 MB' }
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);

    const fn = vi.fn();
    apiClient.onUnauthorized(fn);
    mockFetch({ success: false, time: 't', message: 'unauthorized', data: null }, 401);
    await apiClient.post('/auth/logout').catch(() => {});
    await apiClient.postForm('/ai/attachments', new FormData()).catch(() => {});
    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('throws ApiError with field messages on 422', async () => {
    mockFetch(
      { success: false, time: 't', message: 'validasi', errors: { amount: 'minimal 10000' } },
      422
    );

    await expect(apiClient.post('/topups', { amount: 1 })).rejects.toMatchObject({
      status: 422,
      message: 'validasi',
      fields: { amount: 'minimal 10000' }
    });
  });

  it('reports a network failure as status 0', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('failed to fetch')));

    const error = await apiClient.get('/products').catch((err: unknown) => err);

    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status: 0, message: 'tidak dapat menghubungi server' });
  });

  it('calls onUnauthorized once per 401 batch and re-arms after a success', async () => {
    const fn = vi.fn();
    apiClient.onUnauthorized(fn);
    mockFetch({ success: false, time: 't', message: 'unauthorized', data: null }, 401);

    await apiClient.get('/me').catch(() => {});
    await apiClient.get('/me').catch(() => {});
    expect(fn).toHaveBeenCalledTimes(1);

    mockFetch({ success: true, time: 't', data: { id: 'u1' } });
    await apiClient.get('/auth/session');

    mockFetch({ success: false, time: 't', message: 'unauthorized', data: null }, 401);
    await apiClient.get('/me').catch(() => {});
    expect(fn).toHaveBeenCalledTimes(2);
  });
});
