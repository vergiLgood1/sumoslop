import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { PasswordForm } from './password-form';

function renderForm(props: Partial<Parameters<typeof PasswordForm>[0]> = {}) {
  const onSubmit = vi.fn();
  render(<PasswordForm onSubmit={onSubmit} {...props} />);
  return { onSubmit };
}

describe('PasswordForm', () => {
  it('sends the old and new password once both are filled', async () => {
    const applier = userEvent.setup();
    const { onSubmit } = renderForm();

    await applier.type(screen.getByLabelText(/kata sandi lama/i), 'lama-sekali-12');
    await applier.type(screen.getByLabelText(/^kata sandi baru$/i), 'baru-sekali-34');
    await applier.type(screen.getByLabelText(/ulangi/i), 'baru-sekali-34');
    await applier.click(screen.getByRole('button', { name: /simpan kata sandi/i }));

    expect(onSubmit).toHaveBeenCalledWith({
      old_password: 'lama-sekali-12',
      new_password: 'baru-sekali-34'
    });
  });

  it('catches a mistyped confirmation before the request goes out', async () => {
    const applier = userEvent.setup();
    const { onSubmit } = renderForm();

    await applier.type(screen.getByLabelText(/kata sandi lama/i), 'lama-sekali-12');
    await applier.type(screen.getByLabelText(/^kata sandi baru$/i), 'baru-sekali-34');
    await applier.type(screen.getByLabelText(/ulangi/i), 'baru-sekali-35');
    await applier.click(screen.getByRole('button', { name: /simpan kata sandi/i }));

    expect(await screen.findByText(/tidak sama/i)).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('shows the API field error for a wrong current password', () => {
    renderForm({ errors: { old_password: 'password lama salah' } });

    expect(screen.getByText('password lama salah')).toBeInTheDocument();
  });
});
