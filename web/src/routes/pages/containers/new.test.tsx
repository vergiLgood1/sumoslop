import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { toast } from 'sonner';

import type { ContainerDeployment, ContainerTemplate } from '@/features/containers/api/types';

import { ContainerNewPage } from './new';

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

const templates: ContainerTemplate[] = [
  {
    id: 'nginx',
    display_name: 'Nginx Web Server',
    description: 'Web server statis.',
    image: 'nginx:1.27-alpine',
    container_port: 80,
    default_cpu_millis: 250,
    default_memory_mb: 128,
    is_active: true
  },
  {
    id: 'redis',
    display_name: 'Redis Cache',
    description: 'Cache in-memory.',
    image: 'redis:7-alpine',
    container_port: 6379,
    default_cpu_millis: 500,
    default_memory_mb: 256,
    is_active: true
  }
];

const created: ContainerDeployment = {
  id: 'c-new',
  name: 'cache-saya',
  template_id: 'redis',
  template_display_name: 'Redis Cache',
  image: 'redis:7-alpine',
  status: 'running',
  failure_code: null,
  cpu_millis: 500,
  memory_mb: 256,
  container_port: 6379,
  host_port: 18082,
  access_url: 'http://localhost:18082',
  created_at: '2026-12-19T00:00:00Z',
  updated_at: '2026-12-19T00:00:00Z',
  started_at: '2026-12-19T00:00:00Z',
  stopped_at: null
};

function renderPage(initialPath: string) {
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
          <Route path='/dashboard/containers/new' element={<ContainerNewPage />} />
          <Route path='/dashboard/containers/:id' element={<p>Detail halaman</p>} />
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

describe('ContainerNewPage', () => {
  it('prefills from the template query and navigates to the new deployment', async () => {
    const user = userEvent.setup();
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.includes('/container-templates') && method === 'GET') return envelope(templates);
      if (path.endsWith('/containers') && method === 'POST') return envelope(created, 201);
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage('/dashboard/containers/new?template=redis');

    expect(await screen.findByRole('heading', { name: 'Deploy Container' })).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.getByRole('combobox', { name: 'Template' })).toHaveTextContent('Redis Cache');
    });
    expect(screen.getByRole('combobox', { name: 'CPU' })).toHaveTextContent('500 mCPU');
    expect(screen.getByRole('combobox', { name: 'Memori' })).toHaveTextContent('256 MB');

    await user.type(screen.getByLabelText('Nama'), 'cache-saya');
    await user.click(screen.getByRole('button', { name: 'Deploy container' }));

    await waitFor(() => {
      expect(screen.getByText('Detail halaman')).toBeInTheDocument();
    });
    const post = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
    expect(post).toBeTruthy();
    expect(String(post?.[0])).toContain('/containers');
    expect(JSON.parse(String(post?.[1]?.body))).toEqual({
      name: 'cache-saya',
      template_id: 'redis',
      cpu_millis: 500,
      memory_mb: 256
    });
    expect(toast.success).toHaveBeenCalledWith('Container berhasil dibuat');
  });

  it('shows a server field error without navigating', async () => {
    const user = userEvent.setup();
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input);
      const method = init?.method ?? 'GET';
      if (path.includes('/container-templates') && method === 'GET') return envelope(templates);
      if (path.endsWith('/containers') && method === 'POST') {
        return json(422, {
          success: false,
          time: '2026-12-19T00:00:00Z',
          message: 'data tidak valid',
          errors: { name: 'nama sudah dipakai' }
        });
      }
      throw new Error(`unexpected request: ${method} ${path}`);
    });
    vi.stubGlobal('fetch', fetchMock);

    renderPage('/dashboard/containers/new');
    await waitFor(() => {
      expect(screen.getByRole('combobox', { name: 'Template' })).toHaveTextContent(
        'Nginx Web Server'
      );
    });

    await user.type(screen.getByLabelText('Nama'), 'web-saya');
    await user.click(screen.getByRole('button', { name: 'Deploy container' }));

    expect(await screen.findByText('nama sudah dipakai')).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent('data tidak valid');
    expect(screen.queryByText('Detail halaman')).not.toBeInTheDocument();
    expect(toast.error).toHaveBeenCalledWith('data tidak valid');
  });
});
