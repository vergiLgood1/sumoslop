import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { SectionCard } from './section-card';

describe('SectionCard', () => {
  it('shows the error state without unmounting its siblings', () => {
    render(
      <SectionCard title='Penjualan' query={{ isError: true, error: new Error('x') }}>
        <p>isi grafik</p>
      </SectionCard>
    );

    expect(screen.getByText(/gagal memuat/i)).toBeInTheDocument();
    expect(screen.queryByText('isi grafik')).not.toBeInTheDocument();
  });

  it('shows the skeleton while loading', () => {
    render(
      <SectionCard title='Penjualan' query={{ isLoading: true }}>
        <p>isi grafik</p>
      </SectionCard>
    );

    expect(screen.getByRole('status')).toBeInTheDocument();
    expect(screen.queryByText('isi grafik')).not.toBeInTheDocument();
  });

  it('renders its children when the query succeeds', () => {
    render(
      <SectionCard title='Penjualan' description='7 hari terakhir'>
        <p>isi grafik</p>
      </SectionCard>
    );

    expect(screen.getByText('Penjualan')).toBeInTheDocument();
    expect(screen.getByText('7 hari terakhir')).toBeInTheDocument();
    expect(screen.getByText('isi grafik')).toBeInTheDocument();
  });
});
