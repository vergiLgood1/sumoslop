import { act, render, renderHook, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import * as service from './api/service';
import { RequireAuth } from './components/require-auth';
import { AuthProvider, useAuth } from './context';

vi.mock('./api/service', () => ({
  fetchSession: vi.fn(),
  login: vi.fn(),
  register: vi.fn(),
  logout: vi.fn()
}));

const mocked = vi.mocked(service);

const session = {
  user: {
    id: 'u1',
    name: 'Ani',
    email: 'ani@example.com',
    role: 'user' as const,
    status: 'active' as const
  },
  plan: 'free' as const,
  permissions: [],
  organization: { id: 'personal-u1', name: 'Personal', slug: 'personal' }
};

beforeEach(() => {
  vi.clearAllMocks();
});

describe('AuthProvider', () => {
  it('does not redirect while the session is still loading', () => {
    mocked.fetchSession.mockReturnValue(new Promise(() => {}));

    render(
      <MemoryRouter initialEntries={['/dashboard']}>
        <AuthProvider>
          <Routes>
            <Route
              path='/dashboard'
              element={
                <RequireAuth>
                  <div>isi dashboard</div>
                </RequireAuth>
              }
            />
            <Route path='/auth/sign-in' element={<div>halaman masuk</div>} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>
    );

    expect(screen.getByText('Memuat sesi…')).toBeInTheDocument();
    expect(screen.queryByText('isi dashboard')).not.toBeInTheDocument();
    expect(screen.queryByText('halaman masuk')).not.toBeInTheDocument();
  });

  it('redirects to sign-in when the boot session is rejected', async () => {
    mocked.fetchSession.mockRejectedValue(new Error('401'));

    render(
      <MemoryRouter initialEntries={['/dashboard']}>
        <AuthProvider>
          <Routes>
            <Route
              path='/dashboard'
              element={
                <RequireAuth>
                  <div>isi dashboard</div>
                </RequireAuth>
              }
            />
            <Route path='/auth/sign-in' element={<div>halaman masuk</div>} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>
    );

    expect(await screen.findByText('halaman masuk')).toBeInTheDocument();
  });

  it('signIn posts credentials and stores the user', async () => {
    mocked.fetchSession.mockRejectedValue(new Error('401'));
    mocked.login.mockResolvedValue(session);

    const wrapper = ({ children }: { children: React.ReactNode }) => (
      <AuthProvider>{children}</AuthProvider>
    );
    const { result } = renderHook(() => useAuth(), { wrapper });

    await waitFor(() => expect(result.current.isLoaded).toBe(true));

    await act(async () => {
      await result.current.signIn('ani@example.com', 'password123');
    });

    expect(mocked.login).toHaveBeenCalledWith('ani@example.com', 'password123');
    expect(result.current.isSignedIn).toBe(true);
    expect(result.current.user?.email).toBe('ani@example.com');
  });

  it('adopts a saved profile without refetching the session', async () => {
    mocked.fetchSession.mockResolvedValue(session);

    const wrapper = ({ children }: { children: React.ReactNode }) => (
      <AuthProvider>{children}</AuthProvider>
    );
    const { result } = renderHook(() => useAuth(), { wrapper });

    await waitFor(() => expect(result.current.isSignedIn).toBe(true));

    act(() => {
      result.current.updateUser({ ...session.user, name: 'Ani Setiawan' });
    });

    expect(result.current.user?.name).toBe('Ani Setiawan');
    // The shell already holds the account; a second round trip would only race it.
    expect(mocked.fetchSession).toHaveBeenCalledTimes(1);
  });

  it('signOut clears local state even when the logout call fails', async () => {
    mocked.fetchSession.mockResolvedValue(session);
    mocked.logout.mockRejectedValue(new Error('offline'));

    const wrapper = ({ children }: { children: React.ReactNode }) => (
      <AuthProvider>{children}</AuthProvider>
    );
    const { result } = renderHook(() => useAuth(), { wrapper });

    await waitFor(() => expect(result.current.isSignedIn).toBe(true));

    await act(async () => {
      await result.current.signOut();
    });

    expect(result.current.isSignedIn).toBe(false);
    expect(result.current.user).toBeNull();
  });
});
