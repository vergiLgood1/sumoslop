import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import type { AIUsage } from '../api/types';

import { UsageTable } from './usage-table';

const succeeded: AIUsage = {
  id: 'usage-1',
  model_id: 'gpt-4o-mini',
  channel: 'api',
  api_key_id: 'key-1',
  status: 'succeeded',
  prompt_tokens: 100,
  completion_tokens: 50,
  total_tokens: 150,
  cost: 6,
  failure_code: null,
  created_at: '2026-12-18T01:00:00Z',
  completed_at: '2026-12-18T01:00:01Z'
};

const failed: AIUsage = {
  ...succeeded,
  id: 'usage-2',
  model_id: 'qwen3.7-flash',
  channel: 'playground',
  api_key_id: null,
  status: 'failed',
  prompt_tokens: 0,
  completion_tokens: 0,
  total_tokens: 0,
  cost: 0,
  failure_code: 'context_length_exceeded'
};

const pending: AIUsage = {
  ...succeeded,
  id: 'usage-3',
  model_id: 'deepseek-v4-flash',
  status: 'pending',
  prompt_tokens: 0,
  completion_tokens: 0,
  total_tokens: 0,
  cost: 0,
  completed_at: null
};

function renderTable(overrides: Partial<Parameters<typeof UsageTable>[0]> = {}) {
  const onPageChange = vi.fn();
  render(
    <UsageTable
      items={[succeeded, failed, pending]}
      total={12}
      page={1}
      limit={10}
      onPageChange={onPageChange}
      {...overrides}
    />
  );
  return { onPageChange };
}

describe('UsageTable', () => {
  it('renders tokens, IDR cost, channel and readable status labels', () => {
    renderTable();

    const okRow = screen.getByText('gpt-4o-mini').closest('tr') as HTMLElement;
    expect(within(okRow).getByText('API')).toBeInTheDocument();
    expect(within(okRow).getByText('Berhasil')).toBeInTheDocument();
    expect(within(okRow).getByText('150')).toBeInTheDocument();
    expect(within(okRow).getByText(/Rp\s?6/)).toBeInTheDocument();

    const failedRow = screen.getByText('qwen3.7-flash').closest('tr') as HTMLElement;
    expect(within(failedRow).getByText('Playground')).toBeInTheDocument();
    expect(within(failedRow).getByText('Gagal')).toBeInTheDocument();
    expect(within(failedRow).getByText('Melebihi context')).toBeInTheDocument();

    const pendingRow = screen.getByText('deepseek-v4-flash').closest('tr') as HTMLElement;
    expect(within(pendingRow).getByText('Diproses')).toBeInTheDocument();
  });

  it('paginates with previous and next controls', async () => {
    const user = userEvent.setup();
    const { onPageChange } = renderTable();

    expect(screen.getByText('Menampilkan 3 dari 12 pemakaian')).toBeInTheDocument();
    expect(screen.getByText('1 / 2')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Sebelumnya' })).toBeDisabled();

    await user.click(screen.getByRole('button', { name: 'Berikutnya' }));
    expect(onPageChange).toHaveBeenCalledWith(2);
  });

  it('shows empty, error and loading states', () => {
    const { rerender } = render(
      <UsageTable items={[]} total={0} page={1} limit={10} onPageChange={vi.fn()} />
    );
    expect(screen.getByText('Belum ada pemakaian AI.')).toBeInTheDocument();

    rerender(
      <UsageTable items={[]} total={0} page={1} limit={10} onPageChange={vi.fn()} isError />
    );
    expect(screen.getByText(/Gagal memuat usage/)).toBeInTheDocument();

    rerender(
      <UsageTable
        items={[succeeded]}
        total={1}
        page={1}
        limit={10}
        onPageChange={vi.fn()}
        isLoading
      />
    );
    expect(screen.queryByText('gpt-4o-mini')).not.toBeInTheDocument();
  });
});
