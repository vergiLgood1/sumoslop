import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { Sales } from './sales';

describe('Sales', () => {
  it('renders an AI usage debit with the Pemakaian label and AI icon', () => {
    render(
      <Sales
        data={[
          {
            id: 7,
            amount: -6,
            kind: 'usage',
            createdAt: '2026-12-18T08:00:00Z'
          }
        ]}
      />
    );

    const label = screen.getByText('Pemakaian');
    expect(label).toBeInTheDocument();
    const row = label.closest('li') as HTMLElement;
    expect(row.querySelector('svg.tabler-icon-sparkles')).toBeInTheDocument();
    expect(screen.getByText(/Rp\s?6/)).toBeInTheDocument();
  });
});
