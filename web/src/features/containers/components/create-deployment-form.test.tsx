import type { ComponentProps } from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { ContainerTemplate } from '../api/types';

import { CreateDeploymentForm } from './create-deployment-form';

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

function renderForm(overrides: Partial<ComponentProps<typeof CreateDeploymentForm>> = {}) {
  const props = {
    templates,
    onSubmit: vi.fn(),
    ...overrides
  };
  render(<CreateDeploymentForm {...props} />);
  return props;
}

async function pick(user: ReturnType<typeof userEvent.setup>, label: string, option: string) {
  await user.click(screen.getByRole('combobox', { name: label }));
  await user.click(await screen.findByRole('option', { name: option }));
}

describe('CreateDeploymentForm', () => {
  it('preselects the default template and its resources', () => {
    renderForm({ defaultTemplateId: 'redis' });
    expect(screen.getByRole('combobox', { name: 'Template' })).toHaveTextContent('Redis Cache');
    expect(screen.getByRole('combobox', { name: 'CPU' })).toHaveTextContent('500 mCPU');
    expect(screen.getByRole('combobox', { name: 'Memori' })).toHaveTextContent('256 MB');
  });

  it('defaults to the first template when no default is provided', () => {
    renderForm();
    expect(screen.getByRole('combobox', { name: 'Template' })).toHaveTextContent(
      'Nginx Web Server'
    );
    expect(screen.getByRole('combobox', { name: 'CPU' })).toHaveTextContent('250 mCPU');
    expect(screen.getByRole('combobox', { name: 'Memori' })).toHaveTextContent('128 MB');
  });

  it('resets CPU and memory when the template changes', async () => {
    const user = userEvent.setup();
    renderForm();
    await pick(user, 'Template', 'Redis Cache');
    expect(screen.getByRole('combobox', { name: 'CPU' })).toHaveTextContent('500 mCPU');
    expect(screen.getByRole('combobox', { name: 'Memori' })).toHaveTextContent('256 MB');
  });

  it('submits the default template resources and name', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn();
    renderForm({ onSubmit });

    await user.type(screen.getByLabelText('Nama'), 'web-saya');
    await user.click(screen.getByRole('button', { name: 'Deploy container' }));

    expect(onSubmit).toHaveBeenCalledWith({
      name: 'web-saya',
      template_id: 'nginx',
      cpu_millis: 250,
      memory_mb: 128
    });
  });

  it('submits selected CPU and memory values', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn();
    renderForm({ onSubmit });

    await user.type(screen.getByLabelText('Nama'), 'web-saya');
    await pick(user, 'CPU', '500 mCPU');
    await pick(user, 'Memori', '256 MB');
    await user.click(screen.getByRole('button', { name: 'Deploy container' }));

    expect(onSubmit).toHaveBeenCalledWith({
      name: 'web-saya',
      template_id: 'nginx',
      cpu_millis: 500,
      memory_mb: 256
    });
  });

  it('validates the name locally and blocks submit', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn();
    renderForm({ onSubmit });

    await user.type(screen.getByLabelText('Nama'), 'Bad');
    await user.click(screen.getByRole('button', { name: 'Deploy container' }));

    expect(screen.getByText('Nama 3-40 karakter')).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('renders server error and field errors', () => {
    renderForm({
      error: 'container limit reached',
      fieldErrors: { name: 'nama sudah dipakai', template_id: 'template tidak aktif' }
    });
    expect(screen.getByRole('alert')).toHaveTextContent('container limit reached');
    expect(screen.getByText('nama sudah dipakai')).toBeInTheDocument();
    expect(screen.getByText('template tidak aktif')).toBeInTheDocument();
  });

  it('disables submit while pending or when templates are empty', () => {
    const { unmount } = render(
      <CreateDeploymentForm templates={templates} onSubmit={vi.fn()} isPending />
    );
    expect(screen.getByRole('button', { name: 'Deploy container' })).toBeDisabled();
    unmount();

    render(<CreateDeploymentForm templates={[]} onSubmit={vi.fn()} />);
    expect(screen.getByRole('button', { name: 'Deploy container' })).toBeDisabled();
    expect(screen.getByText('Belum ada template container aktif.')).toBeInTheDocument();
  });
});
