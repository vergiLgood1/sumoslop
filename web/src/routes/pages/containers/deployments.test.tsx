import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { toast } from 'sonner';

import type { ContainerDeployment } from '@/features/containers/api/types';

import { DeploymentsPage } from './deployments';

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

function deployment(overrides: Partial<ContainerDeployment>): ContainerDeployment {
  return {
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
    stopped_at: null,
    ...overrides
  };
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
      <MemoryRouter>
        <DeploymentsPage />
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

describe('DeploymentsPage', () => {
  it('renders heading, header action, rows, and runs start and delete actions', async () => {
    const user = userEvent.setup();
    const running = deployment({});
    const stopped = deployment({
      id: 'c2',
      name: 'web-stop',
      status: 'stopped',
      access_url: null,
      host_port: null,
      stopped_at: '2026-12-19T00:05:00Z'
    });
    let deployments = [running, stopped];
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.endsWith('/containers') && method === 'GET') return envelope(deployments);
      if (path.includes('/containers/c2/start') && method === 'POST') {
        deployments = [
          running,
          { ...stopped, status: 'running', access_url: 'http://localhost:18081' }
        ];
        return envelope(deployments[1]);
      }
      if (path.includes('/containers/c1') && method === 'DELETE') {
        deployments = [deployments[1]];
        return envelope({ id: 'c1', deleted: true });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage();

    expect(await screen.findByRole('heading', { name: 'Container' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Deploy container' })).toHaveAttribute(
      'href',
      '/dashboard/containers/new'
    );
    expect(await screen.findByText('web-saya')).toBeInTheDocument();
    expect(screen.getByText('Berjalan')).toBeInTheDocument();
    expect(screen.getByText('web-stop')).toBeInTheDocument();
    expect(screen.getAllByText('Berhenti').length).toBeGreaterThan(0);

    await user.click(screen.getByRole('button', { name: 'Mulai web-stop' }));
    await waitFor(() => {
      expect(
        fetchMock.mock.calls.some(
          ([url, init]) => String(url).includes('/containers/c2/start') && init?.method === 'POST'
        )
      ).toBe(true);
    });
    expect(await screen.findByRole('button', { name: 'Hentikan web-stop' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    expect(await screen.findByText('Hapus container?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Hapus' }));
    await waitFor(() => {
      expect(
        fetchMock.mock.calls.some(
          ([url, init]) => String(url).includes('/containers/c1') && init?.method === 'DELETE'
        )
      ).toBe(true);
    });
    expect(toast.success).toHaveBeenCalledWith('Container dihapus');
  });

  it('shows loading error state and mutation error toast', async () => {
    const user = userEvent.setup();
    const first = deployment({});
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.endsWith('/containers') && method === 'GET') return envelope([first]);
      if (path.includes('/containers/c1/stop') && method === 'POST') {
        return json(502, {
          success: false,
          time: '2026-12-19T00:00:00Z',
          message: 'runtime gagal'
        });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage();
    expect(await screen.findByText('web-saya')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Hentikan web-saya' }));
    await waitFor(() => {
      expect(toast.error).toHaveBeenCalledWith('runtime gagal');
    });
  });

  it('shows the error row when the list query fails', async () => {
    const fetchMock = vi.fn(async () =>
      json(500, { success: false, time: '2026-12-19T00:00:00Z', message: 'server error' })
    );
    vi.stubGlobal('fetch', fetchMock);

    renderPage();
    expect(await screen.findByText(/Gagal memuat container/)).toBeInTheDocument();
  });
});
