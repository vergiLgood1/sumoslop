import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { CreateKeyDialog } from './create-key-dialog';

function renderDialog(overrides: Partial<Parameters<typeof CreateKeyDialog>[0]> = {}) {
  const onSubmit = vi.fn();
  render(
    <CreateKeyDialog
      open
      onOpenChange={vi.fn()}
      onSubmit={onSubmit}
      {...overrides}
    />
  );
  return { onSubmit };
}

describe('CreateKeyDialog', () => {
  it('trims the name before creating the key', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    await user.type(screen.getByLabelText('Nama key'), '  produksi  ');
    await user.click(screen.getByRole('button', { name: 'Buat key' }));

    expect(onSubmit).toHaveBeenCalledWith('produksi');
  });

  it('requires a non-empty name', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Buat key' }));

    expect(await screen.findByText('Nama API key wajib diisi')).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('shows a server error and disables submit while pending', () => {
    renderDialog({ error: 'nama tidak valid', isPending: true });

    expect(screen.getByRole('alert')).toHaveTextContent('nama tidak valid');
    expect(screen.getByRole('button', { name: /buat key/i })).toBeDisabled();
  });
});
