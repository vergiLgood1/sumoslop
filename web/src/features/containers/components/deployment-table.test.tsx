import type { ComponentProps } from 'react';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import type { ContainerDeployment } from '../api/types';

import { DeploymentTable } from './deployment-table';

const base: ContainerDeployment = {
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

function renderTable(
  items: ContainerDeployment[],
  overrides: Partial<ComponentProps<typeof DeploymentTable>> = {}
) {
  const props = {
    items,
    onStart: vi.fn(),
    onStop: vi.fn(),
    onRestart: vi.fn(),
    onDelete: vi.fn(),
    ...overrides
  };
  render(
    <MemoryRouter>
      <DeploymentTable {...props} />
    </MemoryRouter>
  );
  return props;
}

describe('DeploymentTable', () => {
  it('renders deployment metadata, link, resource, and access URL', () => {
    renderTable([base]);

    expect(screen.getByRole('link', { name: 'web-saya' })).toHaveAttribute(
      'href',
      '/dashboard/containers/c1'
    );
    expect(screen.getByText('Nginx Web Server')).toBeInTheDocument();
    expect(screen.getByText('nginx:1.27-alpine')).toBeInTheDocument();
    expect(screen.getByText('Berjalan')).toBeInTheDocument();
    expect(screen.getByText('250 mCPU / 128 MB')).toBeInTheDocument();
    const url = screen.getByRole('link', { name: 'http://localhost:18080' });
    expect(url).toHaveAttribute('href', 'http://localhost:18080');
    expect(url).toHaveAttribute('target', '_blank');
  });

  it('renders a dash without an access link when access_url is null', () => {
    renderTable([{ ...base, host_port: null, container_port: null, access_url: null }]);
    expect(screen.queryByRole('link', { name: /http/ })).not.toBeInTheDocument();
    expect(screen.getAllByText('-').length).toBeGreaterThan(0);
  });

  it('shows actions per status and calls callbacks', async () => {
    const user = userEvent.setup();
    const props = renderTable([base]);
    await user.click(screen.getByRole('button', { name: 'Hentikan web-saya' }));
    expect(props.onStop).toHaveBeenCalledWith('c1');

    const stopped = { ...base, id: 'c2', name: 'web-stop', status: 'stopped' as const };
    renderTable([stopped]);
    expect(screen.getByRole('button', { name: 'Mulai web-stop' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Restart web-stop' })).toBeInTheDocument();
  });

  it('confirms delete from the row action', async () => {
    const user = userEvent.setup();
    const props = renderTable([base]);
    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    expect(await screen.findByText('Hapus container?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Batal' }));
    expect(props.onDelete).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    await user.click(await screen.findByRole('button', { name: 'Hapus' }));
    expect(props.onDelete).toHaveBeenCalledWith('c1');
  });

  it('disables only the pending row actions', () => {
    renderTable([base, { ...base, id: 'c2', name: 'web-two' }], {
      pending: { id: 'c1', action: 'stop' }
    });
    const pendingRow = screen.getByRole('link', { name: 'web-saya' }).closest('tr') as HTMLElement;
    const otherRow = screen.getByRole('link', { name: 'web-two' }).closest('tr') as HTMLElement;
    expect(within(pendingRow).getByRole('button', { name: 'Hentikan web-saya' })).toBeDisabled();
    expect(within(otherRow).getByRole('button', { name: 'Hentikan web-two' })).toBeEnabled();
  });

  it('shows loading, error, and empty states', () => {
    const { rerender } = render(
      <MemoryRouter>
        <DeploymentTable items={[base]} isLoading onStart={vi.fn()} onStop={vi.fn()} onRestart={vi.fn()} onDelete={vi.fn()} />
      </MemoryRouter>
    );
    expect(screen.queryByText('web-saya')).not.toBeInTheDocument();
    expect(document.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(0);

    rerender(
      <MemoryRouter>
        <DeploymentTable items={[]} isError onStart={vi.fn()} onStop={vi.fn()} onRestart={vi.fn()} onDelete={vi.fn()} />
      </MemoryRouter>
    );
    expect(screen.getByText(/Gagal memuat container/)).toBeInTheDocument();

    rerender(
      <MemoryRouter>
        <DeploymentTable items={[]} onStart={vi.fn()} onStop={vi.fn()} onRestart={vi.fn()} onDelete={vi.fn()} />
      </MemoryRouter>
    );
    expect(screen.getByText('Belum ada container')).toBeInTheDocument();
  });
});
