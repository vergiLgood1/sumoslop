import { render, screen } from '@testing-library/react';
import { act } from 'react';
import { MemoryRouter } from 'react-router';
import { afterEach, describe, expect, it } from 'vitest';

import { SidebarProvider } from '@/components/ui/sidebar';
import { AuthProvider, type AuthContextValue } from '@/features/auth/context';
import { resetSessionAccess, setSessionAccess } from '@/lib/access';

import AppSidebar from './app-sidebar';

const baseAuth: AuthContextValue = {
  user: {
    id: 'u1',
    name: 'Sari Wulandari',
    email: 'sari@example.com',
    role: 'user',
    status: 'active'
  },
  plan: 'free',
  permissions: [],
  organization: { id: 'org1', name: 'Personal', slug: 'personal' },
  isLoaded: true,
  isSignedIn: true,
  signIn: async () => {},
  signUp: async () => {},
  signOut: async () => {},
  updateUser: () => {}
};

function renderSidebar(value: Partial<AuthContextValue> = {}) {
  return render(
    <MemoryRouter initialEntries={['/dashboard/overview']}>
      <AuthProvider value={{ ...baseAuth, ...value }}>
        <SidebarProvider>
          <AppSidebar />
        </SidebarProvider>
      </AuthProvider>
    </MemoryRouter>
  );
}

afterEach(() => {
  act(() => resetSessionAccess());
});

describe('AppSidebar', () => {
  it('renders the signed-in account', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));
    renderSidebar();

    expect(screen.getAllByText('Sari Wulandari').length).toBeGreaterThan(0);
    expect(screen.getAllByText('sari@example.com').length).toBeGreaterThan(0);
  });

  it('hides admin navigation from regular users', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));
    renderSidebar();

    expect(screen.queryByRole('link', { name: /users/i })).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: /dashboard/i })).toBeInTheDocument();
  });

  it('shows admin navigation to admins', () => {
    act(() => setSessionAccess({ role: 'admin', permissions: ['admin:all'], plan: 'free' }));
    renderSidebar({
      user: { ...baseAuth.user!, role: 'admin' },
      permissions: ['admin:all']
    });

    expect(screen.getByRole('link', { name: /users/i })).toBeInTheDocument();
  });
});
