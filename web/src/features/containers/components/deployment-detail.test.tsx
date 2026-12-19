import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { formatDateTime } from '@/lib/format';

import type { ContainerDeployment } from '../api/types';

import { DeploymentDetail } from './deployment-detail';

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
  updated_at: '2026-12-19T01:00:00Z',
  started_at: '2026-12-19T00:10:00Z',
  stopped_at: null
};

function renderDetail(overrides: Partial<ContainerDeployment> = {}) {
  const deployment = { ...base, ...overrides };
  const props = {
    deployment,
    onStart: vi.fn(),
    onStop: vi.fn(),
    onRestart: vi.fn(),
    onDelete: vi.fn()
  };
  render(<DeploymentDetail {...props} />);
  return { props, deployment };
}

describe('DeploymentDetail', () => {
  it('renders metadata, resources, access link, and timestamps', () => {
    const { deployment } = renderDetail();

    expect(screen.getByText('web-saya')).toBeInTheDocument();
    expect(screen.getByText('Nginx Web Server')).toBeInTheDocument();
    expect(screen.getByText('nginx:1.27-alpine')).toBeInTheDocument();
    expect(screen.getByText('Berjalan')).toBeInTheDocument();
    expect(screen.getByText('250 mCPU / 128 MB')).toBeInTheDocument();
    expect(screen.getByText('80/TCP')).toBeInTheDocument();

    const link = screen.getByRole('link', { name: 'http://localhost:18080' });
    expect(link).toHaveAttribute('href', 'http://localhost:18080');
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', 'noreferrer');

    expect(screen.getByText(formatDateTime(deployment.created_at))).toBeInTheDocument();
    expect(screen.getByText(formatDateTime(deployment.updated_at))).toBeInTheDocument();
    expect(screen.getByText(formatDateTime(deployment.started_at!))).toBeInTheDocument();
    expect(screen.getByText('Dibuat')).toBeInTheDocument();
    expect(screen.getByText('Diperbarui')).toBeInTheDocument();
    expect(screen.getByText('Mulai')).toBeInTheDocument();
    expect(screen.getByText('Berhenti')).toBeInTheDocument();
  });

  it('shows failure label and placeholder access/timestamps when absent', () => {
    renderDetail({
      status: 'failed',
      failure_code: 'runtime_unavailable',
      access_url: null,
      host_port: null,
      container_port: null,
      started_at: null,
      stopped_at: null
    });

    expect(screen.getByText('Gagal')).toBeInTheDocument();
    expect(screen.getByText('Runtime tidak tersedia')).toBeInTheDocument();
    expect(screen.getByText('Tidak ada URL akses')).toBeInTheDocument();
    expect(screen.getAllByText('-').length).toBeGreaterThanOrEqual(2);
  });

  it('fires lifecycle callbacks', async () => {
    const user = userEvent.setup();
    const { props } = renderDetail();

    await user.click(screen.getByRole('button', { name: 'Hentikan web-saya' }));
    await user.click(screen.getByRole('button', { name: 'Restart web-saya' }));
    expect(props.onStop).toHaveBeenCalledTimes(1);
    expect(props.onRestart).toHaveBeenCalledTimes(1);
  });

  it('shows start for stopped and confirms deletion', async () => {
    const user = userEvent.setup();
    const { props } = renderDetail({ status: 'stopped' });

    await user.click(screen.getByRole('button', { name: 'Mulai web-saya' }));
    expect(props.onStart).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    expect(await screen.findByText('Hapus container?')).toBeInTheDocument();
    await user.click(await screen.findByRole('button', { name: 'Hapus' }));
    expect(props.onDelete).toHaveBeenCalledTimes(1);
  });
});
