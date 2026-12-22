import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { AIChatPage } from './chat';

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

function json(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body
  };
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('AIChatPage', () => {
  it('posts the conversation and invalidates wallet, usage, and overview caches', async () => {
    const user = userEvent.setup();
    let body: unknown = null;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.includes('/ai/models') && method === 'GET') {
        return json(200, {
          success: true,
          time: '2026-12-18T00:00:00Z',
          data: [model]
        });
      }
      if (path.includes('/ai/playground/chat') && method === 'POST') {
        body = JSON.parse(String(init?.body));
        return json(200, {
          success: true,
          time: '2026-12-18T00:00:00Z',
          data: {
            id: 'chatcmpl-1',
            object: 'chat.completion',
            created: 1766000000,
            model: 'gpt-4o-mini',
            choices: [
              {
                index: 0,
                message: { role: 'assistant', content: 'halo juga' },
                finish_reason: 'stop'
              }
            ],
            usage: { prompt_tokens: 100, completion_tokens: 50, total_tokens: 150 },
            cost: 6
          }
        });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    const client = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } }
    });
    client.setQueryData(['wallet', 'balance'], { balance: 10000 });
    client.setQueryData(['overview', 'summary'], { balance: 10000 });
    client.setQueryData(['ai', 'usage', { page: 1, limit: 10 }], {
      items: [],
      total: 0,
      page: 1,
      limit: 10
    });

    render(
      <QueryClientProvider client={client}>
        <AIChatPage />
      </QueryClientProvider>
    );

    await waitFor(() => expect(screen.getByLabelText('Pesan')).toBeEnabled());
    await user.type(screen.getByLabelText('Pesan'), 'halo');
    await user.click(screen.getByRole('button', { name: 'Kirim' }));

    expect(await screen.findByText('halo juga')).toBeInTheDocument();
    expect(screen.getByText(/Rp\s?6/)).toBeInTheDocument();
    expect(body).toEqual({
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: 'halo' }]
    });

    await waitFor(() => {
      expect(client.getQueryState(['wallet', 'balance'])?.isInvalidated).toBe(true);
      expect(client.getQueryState(['overview', 'summary'])?.isInvalidated).toBe(true);
      expect(
        client.getQueryState(['ai', 'usage', { page: 1, limit: 10 }])?.isInvalidated
      ).toBe(true);
    });
  });

  it('uploads and sends an attachment id, then deletes a removed attachment', async () => {
    const user = userEvent.setup();
    let chatBody: unknown = null;
    let uploadForm: FormData | null = null;
    const deleted: string[] = [];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.includes('/ai/models') && method === 'GET') {
        return json(200, {
          success: true,
          time: '2026-12-18T00:00:00Z',
          data: [model]
        });
      }
      if (path.endsWith('/ai/attachments') && method === 'POST') {
        uploadForm = init?.body as FormData;
        const uploaded = uploadForm.get('file') as File;
        return json(201, {
          success: true,
          time: '2026-12-18T00:00:00Z',
          data: {
            id: 'att-1',
            filename: uploaded.name,
            mime_type: uploaded.type || 'text/plain',
            kind: 'text',
            size_bytes: uploaded.size,
            expires_at: '2026-12-18T00:15:00Z'
          }
        });
      }
      if (path.includes('/ai/attachments/') && method === 'DELETE') {
        deleted.push(path);
        return json(200, {
          success: true,
          time: '2026-12-18T00:00:00Z',
          data: { id: 'att-1', deleted: true }
        });
      }
      if (path.includes('/ai/playground/chat') && method === 'POST') {
        chatBody = JSON.parse(String(init?.body));
        return json(200, {
          success: true,
          time: '2026-12-18T00:00:00Z',
          data: {
            id: 'chatcmpl-1',
            object: 'chat.completion',
            created: 1766000000,
            model: 'gpt-4o-mini',
            choices: [
              {
                index: 0,
                message: { role: 'assistant', content: 'sudah dibaca' },
                finish_reason: 'stop'
              }
            ],
            usage: { prompt_tokens: 100, completion_tokens: 50, total_tokens: 150 },
            cost: 6
          }
        });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    const client = new QueryClient({
      defaultOptions: { queries: { retry: false }, mutations: { retry: false } }
    });
    render(
      <QueryClientProvider client={client}>
        <AIChatPage />
      </QueryClientProvider>
    );

    await waitFor(() => expect(screen.getByLabelText('Pesan')).toBeEnabled());
    const file = new File(['halo file'], 'catatan.txt', { type: 'text/plain' });
    await user.upload(screen.getByLabelText('Pilih file lampiran'), file);
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Kirim' })).toBeEnabled()
    );
    expect(uploadForm).toBeInstanceOf(FormData);
    expect((uploadForm as unknown as FormData).get('file')).toBe(file);

    await user.click(screen.getByRole('button', { name: 'Kirim' }));
    expect(await screen.findByText('sudah dibaca')).toBeInTheDocument();
    expect(chatBody).toEqual({
      model: 'gpt-4o-mini',
      messages: [{ role: 'user', content: '' }],
      attachments: ['att-1']
    });

    await user.upload(
      screen.getByLabelText('Pilih file lampiran'),
      new File(['lagi'], 'hapus.txt', { type: 'text/plain' })
    );
    await user.click(
      await screen.findByRole('button', { name: 'Hapus lampiran hapus.txt' })
    );
    await waitFor(() => expect(deleted).toHaveLength(1));
    expect(deleted[0]).toContain('/ai/attachments/att-1');
  });
});
