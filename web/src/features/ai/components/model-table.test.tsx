import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import type { AIModel } from '../api/types';

import { ModelTable } from './model-table';

const model: AIModel = {
  id: 'gpt-4o-mini',
  display_name: 'GPT-4o mini',
  description: 'Model cepat untuk chat umum.',
  context_window: 128000,
  max_output_tokens: 16384,
  input_price_per_1m: 2000,
  output_price_per_1m: 8000,
  currency: 'IDR',
  supports_vision: true,
  is_active: true
};

describe('ModelTable', () => {
  it('shows model metadata and IDR prices per 1M tokens', () => {
    render(<ModelTable models={[model]} />);

    expect(screen.getByText('GPT-4o mini')).toBeInTheDocument();
    expect(screen.getByText('gpt-4o-mini')).toBeInTheDocument();
    expect(screen.getByText('Model cepat untuk chat umum.')).toBeInTheDocument();
    expect(screen.getByText('128.000')).toBeInTheDocument();
    expect(screen.getByText('16.384')).toBeInTheDocument();
    expect(screen.getByText(/Rp\s?2\.000/)).toBeInTheDocument();
    expect(screen.getByText(/Rp\s?8\.000/)).toBeInTheDocument();
    expect(screen.getByText('Aktif')).toBeInTheDocument();
  });

  it('marks an inactive model without hiding its row', () => {
    render(<ModelTable models={[{ ...model, is_active: false }]} />);

    expect(screen.getByText('Nonaktif')).toBeInTheDocument();
    expect(screen.getByText('GPT-4o mini')).toBeInTheDocument();
  });

  it('shows empty, error, and loading states', () => {
    const { rerender } = render(<ModelTable models={[]} />);
    expect(screen.getByText('Belum ada model yang tersedia.')).toBeInTheDocument();

    rerender(<ModelTable models={[]} isError />);
    expect(screen.getByText(/Gagal memuat model/)).toBeInTheDocument();

    rerender(<ModelTable models={[model]} isLoading />);
    expect(screen.queryByText('GPT-4o mini')).not.toBeInTheDocument();
    expect(screen.queryByText('Belum ada model yang tersedia.')).not.toBeInTheDocument();
  });
});
