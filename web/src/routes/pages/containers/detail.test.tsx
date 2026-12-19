import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { toast } from 'sonner';

import type { ContainerDeployment } from '@/features/containers/api/types';

import { ContainerDetailPage } from './detail';

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn()
  }
}));

function json(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body
  };
}

function envelope(data: unknown, status = 200) {
  return json(status, { success: true, time: '2026-12-19T00:00:00Z', data });
}

const running: ContainerDeployment = {
  id: 'c1',
  name: 'web-saya',
  template_id: 'nginx',
  template_display_name: 'Nginx Web Server',
  image: 'nginx:1.27-alpine',
  status: 'running',
  failure_code: null,
  cpu_millis: 250,
  memory_mb: 128,
  container_port: 80,
  host_port: 18080,
  access_url: 'http://localhost:18080',
  created_at: '2026-12-19T00:00:00Z',
  updated_at: '2026-12-19T00:00:00Z',
  started_at: '2026-12-19T00:00:00Z',
  stopped_at: null
};

function renderPage(initialPath = '/dashboard/containers/c1') {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false }
    }
  });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={[initialPath]}>
        <Routes>
          <Route path='/dashboard/containers' element={<p>Daftar container</p>} />
          <Route path='/dashboard/containers/:id' element={<ContainerDetailPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>
  );
}

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('ContainerDetailPage', () => {
  it('renders deployment detail, back link, and stops then refetches', async () => {
    const user = userEvent.setup();
    let current: ContainerDeployment = running;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.endsWith('/containers/c1') && method === 'GET') return envelope(current);
      if (path.includes('/containers/c1/stop') && method === 'POST') {
        current = {
          ...current,
          status: 'stopped',
          stopped_at: '2026-12-19T02:00:00Z',
          updated_at: '2026-12-19T02:00:00Z'
        };
        return envelope(current);
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage();

    expect(
      await screen.findByRole('heading', { name: 'Detail Container' })
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Kembali' })).toHaveAttribute(
      'href',
      '/dashboard/containers'
    );
    expect(await screen.findByText('web-saya')).toBeInTheDocument();
    expect(screen.getByText('Berjalan')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Hentikan web-saya' }));

    expect(await screen.findByRole('button', { name: 'Mulai web-saya' })).toBeInTheDocument();
    expect(screen.queryByText('Berjalan')).not.toBeInTheDocument();
    await waitFor(() => {
      expect(
        fetchMock.mock.calls.some(
          ([url, init]) => String(url).includes('/containers/c1/stop') && init?.method === 'POST'
        )
      ).toBe(true);
    });
    expect(toast.success).toHaveBeenCalledWith('Container dihentikan');
  });

  it('deletes the deployment and navigates back to the list', async () => {
    const user = userEvent.setup();
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.endsWith('/containers/c1') && method === 'GET') return envelope(running);
      if (path.endsWith('/containers/c1') && method === 'DELETE') {
        return envelope({ id: 'c1', deleted: true });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage();
    expect(await screen.findByText('web-saya')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    expect(await screen.findByText('Hapus container?')).toBeInTheDocument();
    await user.click(await screen.findByRole('button', { name: 'Hapus' }));

    expect(await screen.findByText('Daftar container')).toBeInTheDocument();
    expect(toast.success).toHaveBeenCalledWith('Container dihapus');
  });

  it('shows not found state on 404 with a back link', async () => {
    const fetchMock = vi.fn(async () =>
      json(404, {
        success: false,
        time: '2026-12-19T00:00:00Z',
        message: 'container tidak ditemukan'
      })
    );
    vi.stubGlobal('fetch', fetchMock);

    renderPage('/dashboard/containers/missing');

    expect(await screen.findByText('Container tidak ditemukan')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Kembali' })).toHaveAttribute(
      'href',
      '/dashboard/containers'
    );
  });
});
