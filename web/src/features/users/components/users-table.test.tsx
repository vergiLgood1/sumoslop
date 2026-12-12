import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { User } from '../api/types';

import { UsersTable } from './users-table';

const admin: User = {
  id: 'uuid-admin',
  first_name: 'Ani',
  last_name: 'Rahma',
  email: 'ani@example.com',
  phone: '',
  role: 'admin',
  status: 'active',
  image_url: null,
  created_at: '2026-12-12T00:00:00Z',
  updated_at: '2026-12-12T00:00:00Z'
};

const member: User = {
  ...admin,
  id: 'uuid-member',
  first_name: 'Budi',
  last_name: 'Santoso',
  email: 'budi@example.com',
  role: 'user',
  status: 'suspended'
};

function renderTable(overrides: Partial<Parameters<typeof UsersTable>[0]> = {}) {
  const onPatch = vi.fn();
  render(
    <UsersTable
      users={[admin, member]}
      total={2}
      page={1}
      limit={10}
      search=''
      role='all'
      sort='-created_at'
      currentUserId={admin.id}
      onSearchChange={vi.fn()}
      onRoleChange={vi.fn()}
      onSortChange={vi.fn()}
      onPageChange={vi.fn()}
      onPatch={onPatch}
      {...overrides}
    />
  );
  return { onPatch };
}

describe('UsersTable', () => {
  it('renders each account with its role, status and the page count', () => {
    renderTable();

    expect(screen.getByText('Ani Rahma')).toBeInTheDocument();
    expect(screen.getByText('budi@example.com')).toBeInTheDocument();
    // The header cell and the filter <Select> also read "Pengguna", so assert per row.
    const adminRow = screen.getByText('ani@example.com').closest('tr') as HTMLElement;
    const memberRow = screen.getByText('budi@example.com').closest('tr') as HTMLElement;
    expect(within(adminRow).getByText('Admin')).toBeInTheDocument();
    expect(within(adminRow).getByText('Aktif')).toBeInTheDocument();
    expect(within(memberRow).getByText('Pengguna')).toBeInTheDocument();
    expect(within(memberRow).getByText('Ditangguhkan')).toBeInTheDocument();
    expect(screen.getByText('Menampilkan 2 dari 2 pengguna')).toBeInTheDocument();
  });

  it('refuses to let an admin suspend their own account', async () => {
    const user = userEvent.setup();
    renderTable();

    // The row menu is the only place a self-suspend could start, so it must not be offered.
    await user.click(screen.getByRole('button', { name: `Aksi untuk ${admin.email}` }));

    const suspend = await screen.findByRole('menuitem', { name: /tangguhkan/i });
    expect(suspend).toHaveAttribute('aria-disabled', 'true');
  });

  it('asks for confirmation and sends only the changed field', async () => {
    const user = userEvent.setup();
    const { onPatch } = renderTable();

    await user.click(screen.getByRole('button', { name: `Aksi untuk ${member.email}` }));
    await user.click(await screen.findByRole('menuitem', { name: /jadikan admin/i }));

    expect(onPatch).not.toHaveBeenCalled();
    expect(await screen.findByText(/jadikan Budi admin/i)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Lanjutkan' }));

    expect(onPatch).toHaveBeenCalledWith(member.id, { role: 'admin' });
  });

  it('shows the empty state instead of an empty table', () => {
    renderTable({ users: [], total: 0 });

    expect(screen.getByText('Tidak ada pengguna yang cocok.')).toBeInTheDocument();
  });

  it('labels the selected filter instead of printing its raw value', () => {
    renderTable();

    expect(screen.getByRole('combobox', { name: 'Filter peran' })).toHaveTextContent(
      'Semua peran'
    );
    expect(screen.getByRole('combobox', { name: 'Urutkan' })).toHaveTextContent('Terbaru');
  });
});
