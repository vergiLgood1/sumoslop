import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { ComponentProps } from 'react';

import type { ContainerDeployment } from '../api/types';

import { DeploymentActions } from './deployment-actions';

function deployment(status: ContainerDeployment['status']): ContainerDeployment {
  return {
    id: 'c1',
    name: 'web-saya',
    template_id: 'nginx',
    template_display_name: 'Nginx Web Server',
    image: 'nginx:1.27-alpine',
    status,
    failure_code: null,
    cpu_millis: 250,
    memory_mb: 128,
    container_port: 80,
    host_port: 18080,
    access_url: 'http://localhost:18080',
    created_at: '2026-12-19T00:00:00Z',
    updated_at: '2026-12-19T00:00:00Z',
    started_at: null,
    stopped_at: null
  };
}

function renderActions(
  status: ContainerDeployment['status'],
  overrides: Partial<ComponentProps<typeof DeploymentActions>> = {}
) {
  const props = {
    deployment: deployment(status),
    onStart: vi.fn(),
    onStop: vi.fn(),
    onRestart: vi.fn(),
    onDelete: vi.fn(),
    ...overrides
  };
  render(<DeploymentActions {...props} />);
  return props;
}

describe('DeploymentActions', () => {
  it('shows lifecycle buttons per status with accessible names', () => {
    renderActions('running');
    expect(screen.getByRole('button', { name: 'Hentikan web-saya' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Restart web-saya' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Hapus web-saya' })).toBeInTheDocument();
  });

  it('calls callbacks for start, stop, and restart', async () => {
    const user = userEvent.setup();
    const onStop = vi.fn();
    const onRestart = vi.fn();
    renderActions('running', { onStop, onRestart });

    await user.click(screen.getByRole('button', { name: 'Hentikan web-saya' }));
    await user.click(screen.getByRole('button', { name: 'Restart web-saya' }));
    expect(onStop).toHaveBeenCalledTimes(1);
    expect(onRestart).toHaveBeenCalledTimes(1);
  });

  it('shows only start and delete for failed deployments', () => {
    renderActions('failed');
    expect(screen.getByRole('button', { name: 'Mulai web-saya' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Restart web-saya' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Hapus web-saya' })).toBeInTheDocument();
  });

  it('shows no lifecycle buttons while creating', () => {
    renderActions('creating');
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('confirms deletion and allows cancelling', async () => {
    const user = userEvent.setup();
    const onDelete = vi.fn();
    renderActions('stopped', { onDelete });

    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    expect(await screen.findByText('Hapus container?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Batal' }));
    expect(onDelete).not.toHaveBeenCalled();

    await user.click(screen.getByRole('button', { name: 'Hapus web-saya' }));
    await user.click(await screen.findByRole('button', { name: 'Hapus' }));
    expect(onDelete).toHaveBeenCalledTimes(1);
  });

  it('disables actions while an action is pending', () => {
    renderActions('running', { pendingAction: 'stop' });
    expect(screen.getByRole('button', { name: 'Hentikan web-saya' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Restart web-saya' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Hapus web-saya' })).toBeDisabled();
  });
});
