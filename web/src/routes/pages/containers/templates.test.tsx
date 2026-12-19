import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { afterEach, describe, expect, it, vi } from 'vitest';

import type { ContainerTemplate } from '@/features/containers/api/types';

import { ContainerTemplatesPage } from './templates';

function json(status: number, body: unknown) {
  return {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body
  };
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
  }
];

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
        <ContainerTemplatesPage />
      </MemoryRouter>
    </QueryClientProvider>
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('ContainerTemplatesPage', () => {
  it('renders heading, templates, and deploy links', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        json(200, { success: true, time: '2026-12-19T00:00:00Z', data: templates })
      )
    );

    renderPage();

    expect(
      await screen.findByRole('heading', { name: 'Template Container' })
    ).toBeInTheDocument();
    expect(await screen.findByText('Nginx Web Server')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Deploy Nginx Web Server' })).toHaveAttribute(
      'href',
      '/dashboard/containers/new?template=nginx'
    );
  });
});
