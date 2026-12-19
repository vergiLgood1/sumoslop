import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ContainerStatusBadge } from './container-status-badge';

describe('ContainerStatusBadge', () => {
  it.each([
    ['creating', 'Membuat'],
    ['running', 'Berjalan'],
    ['stopped', 'Berhenti'],
    ['failed', 'Gagal']
  ] as const)('renders the Indonesian label for %s', (status, label) => {
    render(<ContainerStatusBadge status={status} />);
    expect(screen.getByText(label)).toBeInTheDocument();
  });

  it('renders failure labels for safe failure codes', () => {
    const { rerender } = render(
      <ContainerStatusBadge status='failed' failureCode='runtime_unavailable' />
    );
    expect(screen.getByText('Runtime tidak tersedia')).toBeInTheDocument();

    rerender(<ContainerStatusBadge status='failed' failureCode='container_exited' />);
    expect(screen.getByText('Container berhenti')).toBeInTheDocument();
  });
});
