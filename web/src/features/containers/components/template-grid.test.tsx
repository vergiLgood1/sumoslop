import type { ComponentProps } from 'react';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';

import type { ContainerTemplate } from '../api/types';

import { TemplateGrid } from './template-grid';

const templates: ContainerTemplate[] = [
  {
    id: 'nginx',
    display_name: 'Nginx Web Server',
    description: 'Web server statis ringan.',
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
    default_cpu_millis: 250,
    default_memory_mb: 128,
    is_active: true
  },
  {
    id: 'worker',
    display_name: 'Alpine Worker',
    description: 'Worker tanpa port.',
    image: 'alpine:3.20',
    container_port: null,
    default_cpu_millis: 250,
    default_memory_mb: 128,
    is_active: true
  }
];

function renderGrid(props: ComponentProps<typeof TemplateGrid>) {
  return render(
    <MemoryRouter>
      <TemplateGrid {...props} />
    </MemoryRouter>
  );
}

describe('TemplateGrid', () => {
  it('renders template cards with metadata, ports, resources, and deploy links', () => {
    renderGrid({ templates });

    expect(screen.getByText('Nginx Web Server')).toBeInTheDocument();
    expect(screen.getByText('Redis Cache')).toBeInTheDocument();
    expect(screen.getByText('Alpine Worker')).toBeInTheDocument();
    expect(screen.getByText('Web server statis ringan.')).toBeInTheDocument();
    expect(screen.getByText('nginx:1.27-alpine')).toBeInTheDocument();
    expect(screen.getByText('Port 80/TCP')).toBeInTheDocument();
    expect(screen.getByText('Port 6379/TCP')).toBeInTheDocument();
    expect(screen.getByText('Tanpa port')).toBeInTheDocument();
    expect(screen.getAllByText('250 mCPU / 128 MB')).toHaveLength(3);

    const redisLink = screen.getByRole('link', { name: 'Deploy Redis Cache' });
    expect(redisLink).toHaveAttribute('href', '/dashboard/containers/new?template=redis');
  });

  it('shows loading skeletons without template data', () => {
    renderGrid({ templates, isLoading: true });
    expect(screen.queryByText('Nginx Web Server')).not.toBeInTheDocument();
    expect(document.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(0);
  });

  it('shows error and empty states', () => {
    const { rerender } = render(
      <MemoryRouter>
        <TemplateGrid templates={[]} isError />
      </MemoryRouter>
    );
    expect(screen.getByText(/Gagal memuat template/)).toBeInTheDocument();

    rerender(
      <MemoryRouter>
        <TemplateGrid templates={[]} />
      </MemoryRouter>
    );
    expect(screen.getByText('Belum ada template container aktif.')).toBeInTheDocument();
  });
});
