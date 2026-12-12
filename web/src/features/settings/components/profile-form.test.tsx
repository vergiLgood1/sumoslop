import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { SessionUser } from '@/features/auth/api/types';

import { ProfileForm } from './profile-form';

const user: SessionUser = {
  id: 'u1',
  name: 'Ani Rahma',
  email: 'ani@example.com',
  role: 'user',
  status: 'active'
};

function renderForm(props: Partial<Parameters<typeof ProfileForm>[0]> = {}) {
  const onSubmit = vi.fn();
  render(<ProfileForm user={user} onSubmit={onSubmit} {...props} />);
  return { onSubmit };
}

describe('ProfileForm', () => {
  it('starts from the signed-in account', () => {
    renderForm();

    expect(screen.getByLabelText(/nama/i)).toHaveValue('Ani Rahma');
    expect(screen.getByLabelText(/email/i)).toHaveValue('ani@example.com');
  });

  it('sends the name that was changed', async () => {
    const applier = userEvent.setup();
    const { onSubmit } = renderForm();

    const name = screen.getByLabelText(/nama/i);
    await applier.clear(name);
    await applier.type(name, 'Ani Setiawan');
    await applier.click(screen.getByRole('button', { name: /simpan profil/i }));

    expect(onSubmit).toHaveBeenCalledWith({ name: 'Ani Setiawan' });
  });

  it('keeps the save button off until something actually changed', async () => {
    const applier = userEvent.setup();
    const { onSubmit } = renderForm();

    expect(screen.getByRole('button', { name: /simpan profil/i })).toBeDisabled();

    await applier.type(screen.getByLabelText(/nama/i), '!');
    await applier.click(screen.getByRole('button', { name: /simpan profil/i }));

    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('shows the field error the API returned', () => {
    renderForm({ errors: { name: 'nama tidak boleh kosong' } });

    expect(screen.getByText('nama tidak boleh kosong')).toBeInTheDocument();
  });
});
