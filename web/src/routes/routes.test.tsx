import { render, screen } from '@testing-library/react';
import { RouterProvider } from 'react-router';
import { describe, expect, it } from 'vitest';

import type { AuthContextValue } from '@/features/auth/context';

import { makeMemoryRouter } from './router';

const signedIn: AuthContextValue = {
  user: {
    id: 'u1',
    name: 'Ani',
    email: 'ani@example.com',
    role: 'admin',
    status: 'active'
  },
  plan: 'pro',
  permissions: ['admin:all'],
  organization: { id: 'personal-u1', name: 'Personal', slug: 'personal' },
  isLoaded: true,
  isSignedIn: true,
  signIn: async () => {},
  signUp: async () => {},
  signOut: async () => {},
  updateUser: () => {}
};

const ROUTES = [
  '/dashboard/overview',
  '/dashboard/product',
  '/dashboard/product/new',
  '/dashboard/product/42',
  '/dashboard/users',
  '/dashboard/settings',
  '/dashboard/settings/profile',
  '/dashboard/settings/account',
  '/dashboard/settings/appearance',
  '/dashboard/profile',
  '/dashboard/billing',
  '/dashboard/managed-payment',
  '/dashboard/ai/models',
  '/dashboard/ai/chat',
  '/dashboard/ai/api-keys',
  '/dashboard/ai/usage',
  '/dashboard/containers',
  '/dashboard/containers/new',
  '/dashboard/containers/templates',
  '/dashboard/containers/c1',
  '/maintenance',
  '/dashboard/route-that-does-not-exist'
];

const REMOVED_ROUTES = [
  '/dashboard/chat',
  '/dashboard/ai-chat',
  '/dashboard/kanban',
  '/dashboard/notifications',
  '/dashboard/settings/notifications',
  '/dashboard/workspaces',
  '/dashboard/workspaces/team',
  '/dashboard/exclusive',
  '/dashboard/elements/states',
  '/dashboard/elements/icons',
  '/dashboard/forms',
  '/dashboard/forms/basic',
  '/dashboard/forms/advanced',
  '/dashboard/forms/multi-step',
  '/dashboard/forms/sheet-form',
  '/dashboard/react-query'
];

describe('route table', () => {
  it.each(ROUTES)('renders %s without crashing', (path) => {
    render(<RouterProvider router={makeMemoryRouter(path, signedIn)} />);

    // Dashboard routes render their content inside the shell's single <main>; the
    // maintenance page is standalone, so it only has to render something.
    if (path.startsWith('/dashboard')) {
      expect(screen.getByRole('main')).toBeInTheDocument();
    } else {
      expect(screen.getByText('Pemeliharaan')).toBeInTheDocument();
    }
  });

  it.each(REMOVED_ROUTES)('no longer serves %s', async (path) => {
    render(<RouterProvider router={makeMemoryRouter(path, signedIn)} />);

    expect(
      await screen.findByRole('heading', { name: 'Halaman tidak ditemukan' })
    ).toBeInTheDocument();
  });

  const CONTENT: Array<{ path: string; find: () => Promise<HTMLElement> }> = [
    { path: '/dashboard/ai/models', find: () => screen.findByRole('heading', { name: 'Model AI' }) },
    {
      path: '/dashboard/ai/chat',
      find: () => screen.findByRole('heading', { name: 'Chat AI' })
    },
    { path: '/dashboard/ai/api-keys', find: () => screen.findByRole('heading', { name: 'API Keys' }) },
    { path: '/dashboard/ai/usage', find: () => screen.findByRole('heading', { name: 'Usage' }) },
    { path: '/dashboard/containers', find: () => screen.findByRole('heading', { name: 'Container' }) },
    {
      path: '/dashboard/containers/new',
      find: () => screen.findByRole('heading', { name: 'Deploy Container' })
    },
    {
      path: '/dashboard/containers/templates',
      find: () => screen.findByRole('heading', { name: 'Template Container' })
    },
    {
      path: '/dashboard/containers/c1',
      find: () => screen.findByRole('heading', { name: 'Detail Container' })
    }
  ];

  it.each(CONTENT)('renders the content of $path', async ({ path, find }) => {
    render(<RouterProvider router={makeMemoryRouter(path, signedIn)} />);

    // Pages are lazy chunks, so their content lands a tick after the shell.
    expect(await find()).toBeInTheDocument();
  });

  it('redirects the root to the overview', () => {
    render(<RouterProvider router={makeMemoryRouter('/', signedIn)} />);

    expect(screen.getByRole('main')).toBeInTheDocument();
  });

  it('shows the auth pages when signed out', () => {
    const signedOut: AuthContextValue = {
      ...signedIn,
      user: null,
      isSignedIn: false,
      plan: 'free',
      permissions: [],
      organization: null
    };

    render(<RouterProvider router={makeMemoryRouter('/auth/sign-in', signedOut)} />);

    expect(screen.getByRole('heading', { name: 'Masuk' })).toBeInTheDocument();
  });

  it('sends a signed-out visitor from a dashboard route to sign-in', () => {
    const signedOut: AuthContextValue = {
      ...signedIn,
      user: null,
      isSignedIn: false,
      plan: 'free',
      permissions: [],
      organization: null
    };

    render(<RouterProvider router={makeMemoryRouter('/dashboard/overview', signedOut)} />);

    expect(screen.getByRole('heading', { name: 'Masuk' })).toBeInTheDocument();
  });
});
