import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import type { Transaction } from '../api/types';

import { TransactionTable } from './transaction-table';

const credit: Transaction = {
  id: 2,
  amount: 50000,
  kind: 'topup',
  ref_type: 'topup',
  ref_id: 't1',
  created_at: '2026-12-12T00:00:00Z'
};

const debit: Transaction = { ...credit, id: 1, amount: -25000, kind: 'usage', ref_type: 'usage' };

function renderTable(overrides: Partial<Parameters<typeof TransactionTable>[0]> = {}) {
  render(
    <TransactionTable
      transactions={[credit, debit]}
      total={2}
      page={1}
      limit={10}
      kind='all'
      onKindChange={vi.fn()}
      onPageChange={vi.fn()}
      {...overrides}
    />
  );
}

describe('TransactionTable', () => {
  it('shows a credit as a gain and a debit as a loss', () => {
    renderTable();

    expect(screen.getByText(/\+Rp\s?50\.000/)).toBeInTheDocument();
    expect(screen.getByText(/-Rp\s?25\.000/)).toBeInTheDocument();
  });

  it('names the ledger kind instead of printing the raw value', () => {
    renderTable();

    expect(screen.getByText('Top up')).toBeInTheDocument();
    expect(screen.getByText('Pemakaian')).toBeInTheDocument();
  });

  it('counts the page and keeps an unknown kind readable', () => {
    renderTable({ transactions: [{ ...credit, kind: 'adjustment' }], total: 1, page: 1 });

    expect(screen.getByText('Menampilkan 1 dari 1 transaksi')).toBeInTheDocument();
    expect(screen.getByText('adjustment')).toBeInTheDocument();
  });

  it('shows the empty state instead of an empty table', () => {
    renderTable({ transactions: [], total: 0 });

    expect(screen.getByText('Belum ada transaksi.')).toBeInTheDocument();
  });
});
