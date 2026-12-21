import { Suspense, lazy, type ComponentType } from 'react';
import {
  Navigate,
  createBrowserRouter,
  createMemoryRouter,
  type RouteObject
} from 'react-router';

import type { AuthContextValue } from '@/features/auth/context';

import { DashboardLayout } from './dashboard-layout';
import { ErrorPage } from './pages/error';
import { MaintenancePage } from './pages/maintenance';
import { NotFoundPage } from './pages/not-found';
import { SignInPage } from './pages/auth/sign-in';
import { SignUpPage } from './pages/auth/sign-up';
import { PageFallback } from './page-fallback';
import { RootLayout } from './root-layout';

type PageModule = Record<string, ComponentType>;

/**
 * Routes load their page on navigation, so the shell (and the chart, table, board and
 * form libraries each page pulls in) never lands in the initial bundle.
 */
function lazyPage(loader: () => Promise<PageModule>, name: string) {
  const Page = lazy(() => loader().then((module) => ({ default: module[name] })));

  return (
    <Suspense fallback={<PageFallback />}>
      <Page />
    </Suspense>
  );
}

/**
 * The whole app in one table. Pages are lazy modules under ./pages, so a route is never
 * an inline arrow and the smoke test can walk the table.
 *
 * `authValue` is the test seam: production passes nothing and the provider fetches the
 * session; tests pass a fixed session so guarded routes render without a network.
 */
export function buildRoutes(authValue?: AuthContextValue): RouteObject[] {
  return [
    {
      element: <RootLayout authValue={authValue} />,
      errorElement: <ErrorPage />,
      children: [
        { path: '/', element: <Navigate to='/dashboard/overview' replace /> },
        { path: '/auth/sign-in', element: <SignInPage /> },
        { path: '/auth/sign-up', element: <SignUpPage /> },
        { path: '/maintenance', element: <MaintenancePage /> },
        {
          path: '/dashboard',
          element: <DashboardLayout />,
          children: [
            { index: true, element: <Navigate to='/dashboard/overview' replace /> },
            { path: 'overview', element: lazyPage(() => import('./pages/overview'), 'OverviewPage') },
            { path: 'product', element: lazyPage(() => import('./pages/product/list'), 'ProductPage') },
            {
              path: 'product/new',
              element: lazyPage(() => import('./pages/product/new'), 'ProductNewPage')
            },
            {
              path: 'product/:productId',
              element: lazyPage(() => import('./pages/product/edit'), 'ProductDetailPage')
            },
            { path: 'users', element: lazyPage(() => import('./pages/users'), 'UsersPage') },
            {
              path: 'react-query',
              element: lazyPage(() => import('./pages/react-query'), 'ReactQueryPage')
            },
            { path: 'kanban', element: lazyPage(() => import('./pages/kanban'), 'KanbanPage') },
            { path: 'chat', element: lazyPage(() => import('./pages/chat'), 'ChatPage') },
            { path: 'ai-chat', element: lazyPage(() => import('./pages/ai-chat'), 'AiChatPage') },
            { path: 'ai/models', element: lazyPage(() => import('./pages/ai/models'), 'AIModelsPage') },
            {
              path: 'ai/playground',
              element: lazyPage(() => import('./pages/ai/playground'), 'AIPlaygroundPage')
            },
            {
              path: 'ai/api-keys',
              element: lazyPage(() => import('./pages/ai/api-keys'), 'AIKeysPage')
            },
            { path: 'ai/usage', element: lazyPage(() => import('./pages/ai/usage'), 'AIUsagePage') },
            {
              path: 'containers',
              element: lazyPage(() => import('./pages/containers/deployments'), 'DeploymentsPage')
            },
            {
              path: 'containers/new',
              element: lazyPage(() => import('./pages/containers/new'), 'ContainerNewPage')
            },
            {
              path: 'containers/templates',
              element: lazyPage(
                () => import('./pages/containers/templates'),
                'ContainerTemplatesPage'
              )
            },
            {
              path: 'containers/:id',
              element: lazyPage(() => import('./pages/containers/detail'), 'ContainerDetailPage')
            },
            {
              path: 'notifications',
              element: lazyPage(() => import('./pages/notifications'), 'NotificationsPage')
            },
            { path: 'profile', element: lazyPage(() => import('./pages/profile'), 'ProfilePage') },
            { path: 'billing', element: lazyPage(() => import('./pages/billing'), 'BillingPage') },
            {
              path: 'managed-payment',
              element: lazyPage(() => import('./pages/billing'), 'BillingPage')
            },
            {
              path: 'exclusive',
              element: lazyPage(() => import('./pages/exclusive'), 'ExclusivePage')
            },
            {
              path: 'settings',
              element: lazyPage(() => import('./pages/settings/layout'), 'SettingsLayout'),
              children: [
                {
                  index: true,
                  element: lazyPage(() => import('./pages/settings/index'), 'SettingsIndexPage')
                },
                {
                  path: 'profile',
                  element: lazyPage(
                    () => import('./pages/settings/profile'),
                    'SettingsProfilePage'
                  )
                },
                {
                  path: 'account',
                  element: lazyPage(
                    () => import('./pages/settings/account'),
                    'SettingsAccountPage'
                  )
                },
                {
                  path: 'appearance',
                  element: lazyPage(
                    () => import('./pages/settings/appearance'),
                    'SettingsAppearancePage'
                  )
                },
                {
                  path: 'notifications',
                  element: lazyPage(
                    () => import('./pages/settings/notifications'),
                    'SettingsNotificationsPage'
                  )
                }
              ]
            },
            {
              path: 'workspaces',
              element: lazyPage(() => import('./pages/workspaces/index'), 'WorkspacesPage')
            },
            {
              path: 'workspaces/team',
              element: lazyPage(() => import('./pages/workspaces/team'), 'WorkspacesTeamPage')
            },
            {
              path: 'elements/states',
              element: lazyPage(() => import('./pages/elements/states'), 'ElementsStatesPage')
            },
            {
              path: 'elements/icons',
              element: lazyPage(() => import('./pages/elements/icons'), 'ElementsIconsPage')
            },
            { path: 'forms', element: lazyPage(() => import('./pages/forms/index'), 'FormsPage') },
            {
              path: 'forms/basic',
              element: lazyPage(() => import('./pages/forms/basic'), 'FormsBasicPage')
            },
            {
              path: 'forms/advanced',
              element: lazyPage(() => import('./pages/forms/advanced'), 'FormsAdvancedPage')
            },
            {
              path: 'forms/multi-step',
              element: lazyPage(() => import('./pages/forms/multi-step'), 'FormsMultiStepPage')
            },
            {
              path: 'forms/sheet-form',
              element: lazyPage(() => import('./pages/forms/sheet-form'), 'FormsSheetPage')
            },
            { path: '*', element: <NotFoundPage /> }
          ]
        },
        { path: '*', element: <NotFoundPage /> }
      ]
    }
  ];
}

export const router = createBrowserRouter(buildRoutes());

/** Test-only router: same table, in-memory history, optional fixed session. */
export function makeMemoryRouter(
  initialPath = '/dashboard/overview',
  authValue?: AuthContextValue
) {
  return createMemoryRouter(buildRoutes(authValue), { initialEntries: [initialPath] });
}
