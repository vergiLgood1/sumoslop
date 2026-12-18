import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { toast } from 'sonner';

import { RawKeyDialog } from './raw-key-dialog';

vi.mock('sonner', () => ({
  toast: {
    success: vi.fn(),
    error: vi.fn()
  }
}));

beforeEach(() => {
  vi.clearAllMocks();
});

function renderDialog(rawKey = 'sk-raw-secret') {
  const onOpenChange = vi.fn();
  render(
    <RawKeyDialog
      open
      onOpenChange={onOpenChange}
      rawKey={rawKey}
      keyName='produksi'
    />
  );
  return { onOpenChange };
}

describe('RawKeyDialog', () => {
  it('shows the raw key once with a warning and copies it', async () => {
    const user = userEvent.setup();
    const writeText = vi
      .spyOn(navigator.clipboard, 'writeText')
      .mockResolvedValue(undefined);
    renderDialog();

    expect(screen.getByText(/hanya ditampilkan sekali/i)).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(/tidak bisa dilihat lagi/i);
    expect(screen.getByLabelText('API key')).toHaveValue('sk-raw-secret');

    await user.click(screen.getByRole('button', { name: /salin/i }));

    expect(writeText).toHaveBeenCalledWith('sk-raw-secret');
    expect(toast.success).toHaveBeenCalledWith('API key disalin');
  });

  it('toasts when copying fails', async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValueOnce(
      new Error('denied')
    );
    renderDialog();

    await user.click(screen.getByRole('button', { name: /salin/i }));

    expect(toast.error).toHaveBeenCalledWith('Gagal menyalin API key');
  });

  it('closes when clicking Selesai', async () => {
    const user = userEvent.setup();
    const { onOpenChange } = renderDialog();

    await user.click(screen.getByRole('button', { name: 'Selesai' }));

    expect(onOpenChange).toHaveBeenCalledWith(false);
  });
});
