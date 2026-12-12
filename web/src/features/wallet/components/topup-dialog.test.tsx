import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { Topup } from '../api/types';

import { TopupDialog } from './topup-dialog';

const topup: Topup = {
  id: 't1',
  amount: 50000,
  status: 'pending',
  provider: 'sandbox',
  provider_ref: 'sbx_1',
  payment_url: 'http://localhost:8080/sandbox/pay/sbx_1',
  expires_at: '2026-12-12T01:00:00Z',
  created_at: '2026-12-12T00:00:00Z',
  paid_at: null
};

function renderDialog(overrides: Partial<Parameters<typeof TopupDialog>[0]> = {}) {
  const onSubmit = vi.fn();
  render(
    <TopupDialog
      open
      onOpenChange={vi.fn()}
      onSubmit={onSubmit}
      {...overrides}
    />
  );
  return { onSubmit };
}

describe('TopupDialog', () => {
  it('submits a preset amount', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    await user.click(screen.getByRole('button', { name: /Rp\s?50\.000/ }));
    await user.click(screen.getByRole('button', { name: 'Lanjutkan' }));

    expect(onSubmit).toHaveBeenCalledWith(50000);
  });

  it('refuses an amount below the 10000 minimum', async () => {
    const user = userEvent.setup();
    const { onSubmit } = renderDialog();

    const input = screen.getByLabelText('Nominal (IDR)');
    await user.clear(input);
    await user.type(input, '5000');
    await user.click(screen.getByRole('button', { name: 'Lanjutkan' }));

    expect(await screen.findByText(/Nominal minimal Rp\s?10\.000/)).toBeInTheDocument();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('offers the payment page once the provider has issued a reference', async () => {
    renderDialog({ topup });

    const link = screen.getByRole('link', { name: /buka halaman pembayaran/i });
    expect(link).toHaveAttribute('href', topup.payment_url);
    expect(screen.getByText('Menunggu pembayaran')).toBeInTheDocument();
  });

  it('confirms a paid top-up instead of asking for the payment page again', () => {
    renderDialog({ topup: { ...topup, status: 'paid', paid_at: '2026-12-12T00:05:00Z' } });

    expect(screen.getByText('Pembayaran diterima')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: /buka halaman pembayaran/i })).not.toBeInTheDocument();
  });

  it('surfaces the server error above the form', () => {
    renderDialog({ error: 'nominal di luar batas' });

    expect(screen.getByRole('alert')).toHaveTextContent('nominal di luar batas');
  });
});
