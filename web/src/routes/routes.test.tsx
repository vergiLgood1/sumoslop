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
  '/dashboard/managed-payment',
  '/dashboard/ai/models',
  '/dashboard/ai/playground',
  '/dashboard/ai/api-keys',
  '/dashboard/ai/usage',
  '/dashboard/containers',
  '/dashboard/containers/new',
  '/dashboard/containers/templates',
  '/dashboard/containers/c1',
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

  const PORTED_CONTENT: Array<{ path: string; find: () => Promise<HTMLElement> }> = [
    { path: '/dashboard/kanban', find: () => screen.findByRole('heading', { name: 'Kanban' }) },
    { path: '/dashboard/ai/models', find: () => screen.findByRole('heading', { name: 'Model AI' }) },
    {
      path: '/dashboard/ai/playground',
      find: () => screen.findByRole('heading', { name: 'Playground' })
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
    },
    { path: '/dashboard/chat', find: () => screen.findByPlaceholderText('Search conversations') },
    { path: '/dashboard/ai-chat', find: () => screen.findByRole('button', { name: /restart/i }) },
    {
      path: '/dashboard/notifications',
      find: () => screen.findByRole('heading', { name: 'Notifications' })
    },
    {
      path: '/dashboard/workspaces',
      find: () => screen.findByRole('heading', { name: 'Workspaces' })
    },
    {
      path: '/dashboard/workspaces/team',
      find: () => screen.findByRole('heading', { level: 1, name: 'Team Management' })
    },
    {
      path: '/dashboard/exclusive',
      find: () => screen.findByRole('heading', { name: 'Exclusive Area' })
    },
    { path: '/dashboard/forms', find: () => screen.findByRole('heading', { name: 'Basic Form' }) },
    { path: '/dashboard/forms/basic', find: () => screen.findByRole('heading', { name: 'Basic Form' }) },
    {
      path: '/dashboard/forms/advanced',
      find: () => screen.findByRole('heading', { name: 'Advanced Forms' })
    },
    {
      path: '/dashboard/forms/multi-step',
      find: () => screen.findByRole('heading', { name: 'Multi-Step Form' })
    },
    {
      path: '/dashboard/forms/sheet-form',
      find: () => screen.findByRole('heading', { name: 'Sheet & Dialog Forms' })
    },
    { path: '/dashboard/elements/icons', find: () => screen.findByRole('heading', { name: 'Icons' }) },
    {
      path: '/dashboard/elements/states',
      find: () => screen.findByRole('heading', { name: 'Error & Empty States' })
    },
    {
      path: '/dashboard/react-query',
      find: () => screen.findByRole('heading', { name: 'React Query' })
    }
  ];

  it.each(PORTED_CONTENT)('renders the ported content of $path', async ({ path, find }) => {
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
