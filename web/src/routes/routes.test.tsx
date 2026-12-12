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
  '/dashboard/kanban',
  '/dashboard/chat',
  '/dashboard/ai-chat',
  '/dashboard/notifications',
  '/dashboard/settings',
  '/dashboard/settings/profile',
  '/dashboard/settings/account',
  '/dashboard/settings/appearance',
  '/dashboard/settings/notifications',
  '/dashboard/profile',
  '/dashboard/workspaces',
  '/dashboard/workspaces/team',
  '/dashboard/billing',
  '/dashboard/exclusive',
  '/dashboard/elements/states',
  '/dashboard/elements/icons',
  '/dashboard/forms',
  '/dashboard/forms/basic',
  '/dashboard/forms/advanced',
  '/dashboard/forms/multi-step',
  '/dashboard/forms/sheet-form',
  '/dashboard/react-query',
  '/maintenance',
  '/dashboard/route-that-does-not-exist'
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

  const PORTED_CONTENT: Array<{ path: string; find: () => HTMLElement }> = [
    { path: '/dashboard/kanban', find: () => screen.getByRole('heading', { name: 'Kanban' }) },
    { path: '/dashboard/chat', find: () => screen.getByPlaceholderText('Search conversations') },
    { path: '/dashboard/ai-chat', find: () => screen.getByRole('button', { name: /restart/i }) },
    {
      path: '/dashboard/notifications',
      find: () => screen.getByRole('heading', { name: 'Notifications' })
    },
    {
      path: '/dashboard/workspaces',
      find: () => screen.getByRole('heading', { name: 'Workspaces' })
    },
    {
      path: '/dashboard/workspaces/team',
      find: () => screen.getByRole('heading', { level: 1, name: 'Team Management' })
    },
    {
      path: '/dashboard/exclusive',
      find: () => screen.getByRole('heading', { name: 'Exclusive Area' })
    },
    { path: '/dashboard/forms', find: () => screen.getByRole('heading', { name: 'Basic Form' }) },
    { path: '/dashboard/forms/basic', find: () => screen.getByRole('heading', { name: 'Basic Form' }) },
    {
      path: '/dashboard/forms/advanced',
      find: () => screen.getByRole('heading', { name: 'Advanced Forms' })
    },
    {
      path: '/dashboard/forms/multi-step',
      find: () => screen.getByRole('heading', { name: 'Multi-Step Form' })
    },
    {
      path: '/dashboard/forms/sheet-form',
      find: () => screen.getByRole('heading', { name: 'Sheet & Dialog Forms' })
    },
    { path: '/dashboard/elements/icons', find: () => screen.getByRole('heading', { name: 'Icons' }) },
    {
      path: '/dashboard/elements/states',
      find: () => screen.getByRole('heading', { name: 'Error & Empty States' })
    },
    {
      path: '/dashboard/react-query',
      find: () => screen.getByRole('heading', { name: 'React Query' })
    }
  ];

  it.each(PORTED_CONTENT)('renders the ported content of $path', ({ path, find }) => {
    render(<RouterProvider router={makeMemoryRouter(path, signedIn)} />);

    expect(find()).toBeInTheDocument();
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
