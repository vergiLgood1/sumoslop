import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';

import { SettingsNav } from './settings-nav';

function renderAt(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <SettingsNav />
    </MemoryRouter>
  );
}

describe('SettingsNav', () => {
  it('marks the settings tab the route is on', () => {
    renderAt('/dashboard/settings/account');

    expect(screen.getByRole('link', { name: /akun/i })).toHaveAttribute('aria-current', 'page');
    expect(screen.getByRole('link', { name: /profil/i })).not.toHaveAttribute('aria-current');
  });

  it('offers every settings section', () => {
    renderAt('/dashboard/settings/profile');

    expect(screen.getByRole('link', { name: /profil/i })).toHaveAttribute('aria-current', 'page');
    for (const name of [/profil/i, /akun/i, /tampilan/i, /notifikasi/i]) {
      expect(screen.getByRole('link', { name })).toBeInTheDocument();
    }
  });
});
