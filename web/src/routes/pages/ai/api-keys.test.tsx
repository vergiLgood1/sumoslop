import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { toast } from 'sonner';

import { AIKeysPage } from './api-keys';

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn()
  }
}));

type KeyRecord = {
  id: string;
  name: string;
  key_hint: string;
  status: 'active' | 'revoked';
  created_at: string;
  last_used_at: string | null;
  revoked_at: string | null;
};

const active: KeyRecord = {
  id: 'key-active',
  name: 'produksi',
  key_hint: 'sk-AbCd...wxyz',
  status: 'active',
  created_at: '2026-12-18T00:00:00Z',
  last_used_at: null,
  revoked_at: null
};

function json(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body
  };
}

function envelope(data: unknown, status = 200) {
  return json(status, { success: true, time: '2026-12-18T00:00:00Z', data });
}

function renderPage() {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false }
    }
  });
  return render(
    <QueryClientProvider client={client}>
      <AIKeysPage />
    </QueryClientProvider>
  );
}

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('AIKeysPage', () => {
  it('creates, rotates, and revokes keys with one-time raw dialogs', async () => {
    const user = userEvent.setup();
    const keys: KeyRecord[] = [{ ...active }];

    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';

      if (path.includes('/ai/keys') && method === 'GET') {
        return envelope(keys);
      }
      if (path.endsWith('/ai/keys') && method === 'POST') {
        const created: KeyRecord = {
          ...active,
          id: 'key-new',
          name: 'baru',
          key_hint: 'sk-New1...9999'
        };
        keys.unshift(created);
        return envelope({ ...created, key: 'sk-raw-created' }, 201);
      }
      if (path.includes('/ai/keys/key-active/rotate') && method === 'POST') {
        return envelope({ ...active, key: 'sk-raw-rotated' });
      }
      if (path.endsWith('/ai/keys/key-active') && method === 'DELETE') {
        const revoked: KeyRecord = {
          ...active,
          status: 'revoked',
          revoked_at: '2026-12-18T02:00:00Z'
        };
        keys[keys.findIndex((key) => key.id === active.id)] = revoked;
        return envelope(revoked);
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage();
    expect(await screen.findByText('produksi')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /buat key/i }));
    const createDialog = await screen.findByRole('dialog');
    await user.type(within(createDialog).getByLabelText('Nama key'), 'baru');
    await user.click(within(createDialog).getByRole('button', { name: 'Buat key' }));

    expect(await screen.findByLabelText('API key')).toHaveValue('sk-raw-created');
    expect(toast.success).toHaveBeenCalledWith('API key dibuat');
    await user.click(screen.getByRole('button', { name: 'Selesai' }));

    await waitFor(() => {
      expect(screen.queryByLabelText('API key')).not.toBeInTheDocument();
    });
    expect(await screen.findByText('baru')).toBeInTheDocument();
    expect(screen.queryByText('sk-raw-created')).not.toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Putar produksi' }));
    expect(await screen.findByText('Putar API key?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Putar' }));

    expect(await screen.findByLabelText('API key')).toHaveValue('sk-raw-rotated');
    expect(toast.success).toHaveBeenCalledWith('API key diputar');
    await user.click(screen.getByRole('button', { name: 'Selesai' }));
    await waitFor(() => {
      expect(screen.queryByLabelText('API key')).not.toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: 'Cabut produksi' }));
    expect(await screen.findByText('Cabut API key?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Cabut' }));

    await waitFor(() => {
      const row = screen.getByText('produksi').closest('tr') as HTMLElement;
      expect(within(row).getByText('Dicabut')).toBeInTheDocument();
      expect(within(row).queryByRole('button')).not.toBeInTheDocument();
    });
    expect(toast.success).toHaveBeenCalledWith('API key dicabut');
  });

  it('shows a server error and toast when key creation fails', async () => {
    const user = userEvent.setup();
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.includes('/ai/keys') && method === 'GET') return envelope([active]);
      if (path.endsWith('/ai/keys') && method === 'POST') {
        return json(422, {
          success: false,
          time: '2026-12-18T00:00:00Z',
          message: 'nama tidak valid',
          errors: { code: 'invalid_request' }
        });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage();
    expect(await screen.findByText('produksi')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /buat key/i }));
    const createDialog = await screen.findByRole('dialog');
    await user.type(within(createDialog).getByLabelText('Nama key'), 'baru');
    await user.click(within(createDialog).getByRole('button', { name: 'Buat key' }));

    expect(await screen.findByRole('alert')).toHaveTextContent('nama tidak valid');
    await waitFor(() => {
      expect(toast.error).toHaveBeenCalledWith('nama tidak valid');
    });
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });
});
