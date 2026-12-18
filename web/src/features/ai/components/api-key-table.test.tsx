import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { APIKeyRecord } from '../api/types';

import { ApiKeyTable } from './api-key-table';

const active: APIKeyRecord = {
  id: 'key-active',
  name: 'produksi',
  key_hint: 'sk-AbCd...wxyz',
  status: 'active',
  created_at: '2026-12-18T00:00:00Z',
  last_used_at: null,
  revoked_at: null
};

const revoked: APIKeyRecord = {
  ...active,
  id: 'key-revoked',
  name: 'lama',
  key_hint: 'sk-Old1...0000',
  status: 'revoked',
  last_used_at: '2026-12-18T00:30:00Z',
  revoked_at: '2026-12-18T01:00:00Z'
};

function renderTable(overrides: Partial<Parameters<typeof ApiKeyTable>[0]> = {}) {
  const onRotate = vi.fn();
  const onRevoke = vi.fn();
  render(
    <ApiKeyTable
      keys={[active, revoked]}
      onRotate={onRotate}
      onRevoke={onRevoke}
      {...overrides}
    />
  );
  return { onRotate, onRevoke };
}

describe('ApiKeyTable', () => {
  it('renders hints, statuses, and last-used text without raw keys', () => {
    renderTable();

    expect(screen.getByText('produksi')).toBeInTheDocument();
    expect(screen.getByText('sk-AbCd...wxyz')).toBeInTheDocument();
    expect(screen.getByText('Aktif')).toBeInTheDocument();
    expect(screen.getByText('Dicabut')).toBeInTheDocument();
    expect(screen.getByText('Belum pernah')).toBeInTheDocument();
    expect(screen.queryByText('sk-raw-secret')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Putar lama' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Cabut lama' })).not.toBeInTheDocument();
  });

  it('confirms rotation before calling onRotate', async () => {
    const user = userEvent.setup();
    const { onRotate, onRevoke } = renderTable();

    await user.click(screen.getByRole('button', { name: 'Putar produksi' }));
    expect(onRotate).not.toHaveBeenCalled();
    expect(await screen.findByText('Putar API key?')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Putar' }));
    expect(onRotate).toHaveBeenCalledWith('key-active');
    expect(onRevoke).not.toHaveBeenCalled();
  });

  it('confirms revocation before calling onRevoke', async () => {
    const user = userEvent.setup();
    const { onRotate, onRevoke } = renderTable();

    await user.click(screen.getByRole('button', { name: 'Cabut produksi' }));
    expect(onRevoke).not.toHaveBeenCalled();
    expect(await screen.findByText('Cabut API key?')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Cabut' }));
    expect(onRevoke).toHaveBeenCalledWith('key-active');
    expect(onRotate).not.toHaveBeenCalled();
  });

  it('disables actions for the pending key and shows empty/error states', () => {
    const { rerender } = render(
      <ApiKeyTable
        keys={[active]}
        pendingId={active.id}
        onRotate={vi.fn()}
        onRevoke={vi.fn()}
      />
    );
    expect(screen.getByRole('button', { name: 'Putar produksi' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Cabut produksi' })).toBeDisabled();

    rerender(<ApiKeyTable keys={[]} onRotate={vi.fn()} onRevoke={vi.fn()} />);
    expect(screen.getByText(/Belum ada API key/)).toBeInTheDocument();

    rerender(<ApiKeyTable keys={[]} isError onRotate={vi.fn()} onRevoke={vi.fn()} />);
    expect(screen.getByText(/Gagal memuat API key/)).toBeInTheDocument();

    rerender(
      <ApiKeyTable keys={[active]} isLoading onRotate={vi.fn()} onRevoke={vi.fn()} />
    );
    expect(screen.queryByText('produksi')).not.toBeInTheDocument();
  });
});
