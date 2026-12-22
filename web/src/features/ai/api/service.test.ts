import { afterEach, describe, expect, it, vi } from 'vitest';

import { aiService } from './service';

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

const model = {
  id: 'gpt-4o-mini',
  display_name: 'GPT-4o mini',
  description: 'cepat',
  context_window: 128000,
  max_output_tokens: 16384,
  input_price_per_1m: 2000,
  output_price_per_1m: 8000,
  currency: 'IDR',
  supports_vision: true,
  is_active: true
};

const key = {
  id: 'key-1',
  name: 'produksi',
  key_hint: 'sk-AbCd...wxyz',
  status: 'active',
  created_at: '2026-12-18T00:00:00Z',
  last_used_at: null,
  revoked_at: null
};

const usage = {
  id: 'usage-1',
  model_id: 'gpt-4o-mini',
  channel: 'api',
  api_key_id: 'key-1',
  status: 'succeeded',
  prompt_tokens: 100,
  completion_tokens: 50,
  total_tokens: 150,
  cost: 200,
  failure_code: null,
  created_at: '2026-12-18T00:00:00Z',
  completed_at: '2026-12-18T00:00:01Z'
};

describe('aiService', () => {
  it('lists models from the console envelope', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: [model] });
    const res = await aiService.getModels();
    expect(res).toHaveLength(1);
    expect(res[0].input_price_per_1m).toBe(2000);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toContain('/ai/models');
    expect(init.method).toBe('GET');
    expect(init.credentials).toBe('include');
  });

  it('lists keys without raw values and creates one with a raw key', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: [key] });
    const list = await aiService.getKeys();
    expect(list[0]).not.toHaveProperty('key');

    fetchMock.mockResolvedValueOnce({
      ok: true,
      status: 201,
      json: async () => ({ success: true, time: 't', data: { ...key, key: 'sk-raw-secret' } })
    });
    const created = await aiService.createKey('produksi');
    expect(created.key).toBe('sk-raw-secret');
    const [url, init] = fetchMock.mock.calls[1];
    expect(url).toContain('/ai/keys');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body)).toEqual({ name: 'produksi' });
  });

  it('rotates and revokes keys', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', data: { ...key, key: 'sk-new' } });
    const rotated = await aiService.rotateKey('key-1');
    expect(rotated.key).toBe('sk-new');
    const [rotateUrl, rotateInit] = fetchMock.mock.calls[0];
    expect(rotateUrl).toContain('/ai/keys/key-1/rotate');
    expect(rotateInit.method).toBe('POST');

    fetchMock.mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({ success: true, time: 't', data: { ...key, status: 'revoked' } })
    });
    const revoked = await aiService.revokeKey('key-1');
    expect(revoked.status).toBe('revoked');
    const [revokeUrl, revokeInit] = fetchMock.mock.calls[1];
    expect(revokeUrl).toContain('/ai/keys/key-1');
    expect(revokeInit.method).toBe('DELETE');
  });

  it('paginates usage and maps the total', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', total: 12, data: [usage] });
    const page = await aiService.getUsage({ page: 2, limit: 5 });
    expect(page.total).toBe(12);
    expect(page.items[0].total_tokens).toBe(150);
    expect(page.page).toBe(2);
    const [url] = fetchMock.mock.calls[0];
    expect(url).toContain('page=2');
    expect(url).toContain('limit=5');
  });

  it('maps a playground completion including cost', async () => {
    const fetchMock = mockFetch({
      success: true,
      time: 't',
      data: {
        id: 'chatcmpl-1',
        object: 'chat.completion',
        created: 1766000000,
        model: 'gpt-4o-mini',
        choices: [
          { index: 0, message: { role: 'assistant', content: 'halo juga' }, finish_reason: 'stop' }
        ],
        usage: { prompt_tokens: 100, completion_tokens: 50, total_tokens: 150 },
        cost: 200
      }
    });
    const res = await aiService.playgroundChat({
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }]
    });
    expect(res.content).toBe('halo juga');
    expect(res.cost).toBe(200);
    expect(res.total_tokens).toBe(150);
    expect(res.finish_reason).toBe('stop');
    expect(res.created).toBe('2025-12-17T19:33:20.000Z');
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toContain('/ai/playground/chat');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body).model).toBe('gpt-4o-mini');
  });

  it('uploads a multipart file attachment and deletes it by id', async () => {
    const attachment = {
      id: 'att-1',
      filename: 'catatan.txt',
      mime_type: 'text/plain',
      kind: 'text',
      size_bytes: 9,
      expires_at: '2026-12-22T10:15:00Z'
    };
    const fetchMock = mockFetch({ success: true, time: 't', data: attachment }, 201);
    const file = new File(['halo file'], 'catatan.txt', { type: 'text/plain' });

    const uploaded = await aiService.uploadAttachment(file);

    expect(uploaded).toEqual(attachment);
    const [uploadUrl, uploadInit] = fetchMock.mock.calls[0];
    expect(uploadUrl).toBe('/api/v1/ai/attachments');
    expect(uploadInit.method).toBe('POST');
    expect(uploadInit.credentials).toBe('include');
    expect(uploadInit.headers).toBeUndefined();
    expect(uploadInit.body).toBeInstanceOf(FormData);
    expect((uploadInit.body as FormData).get('file')).toBe(file);

    fetchMock.mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({ success: true, time: 't', data: { id: 'att-1', deleted: true } })
    });
    await expect(aiService.deleteAttachment('att-1')).resolves.toBeUndefined();
    const [deleteUrl, deleteInit] = fetchMock.mock.calls[1];
    expect(deleteUrl).toBe('/api/v1/ai/attachments/att-1');
    expect(deleteInit.method).toBe('DELETE');
    expect(deleteInit.credentials).toBe('include');
  });

  it('propagates attachment API errors', async () => {
    mockFetch(
      {
        success: false,
        time: 't',
        message: 'data tidak valid',
        errors: { file: 'PDF tidak memiliki teks yang dapat dibaca' }
      },
      422
    );
    await expect(
      aiService.uploadAttachment(new File(['%PDF'], 'scan.pdf', { type: 'application/pdf' }))
    ).rejects.toMatchObject({
      status: 422,
      message: 'data tidak valid',
      fields: { file: 'PDF tidak memiliki teks yang dapat dibaca' }
    });
    mockFetch({ success: false, time: 't', message: 'tidak ditemukan' }, 404);
    await expect(aiService.deleteAttachment('att-missing')).rejects.toMatchObject({
      status: 404,
      message: 'tidak ditemukan'
    });
  });

  it('surfaces API errors with status and fields', async () => {
    mockFetch(
      { success: false, time: 't', message: 'saldo tidak mencukupi', errors: { code: 'insufficient_balance' } },
      402
    );
    await expect(aiService.createKey('x')).rejects.toMatchObject({
      status: 402,
      message: 'saldo tidak mencukupi'
    });
  });
});
