import {
  Navigate,
  createBrowserRouter,
  createMemoryRouter,
  type RouteObject
} from 'react-router';

import type { AuthContextValue } from '@/features/auth/context';

import { DashboardLayout } from './dashboard-layout';
import {
  AiChatPage,
  BillingPage,
  ChatPage,
  ElementsIconsPage,
  ElementsStatesPage,
  ErrorPage,
  ExclusivePage,
  FormsAdvancedPage,
  FormsBasicPage,
  FormsMultiStepPage,
  FormsPage,
  FormsSheetPage,
  KanbanPage,
  MaintenancePage,
  NotFoundPage,
  NotificationsPage,
  OverviewPage,
  ProductDetailPage,
  ProductNewPage,
  ProductPage,
  ProfilePage,
  ReactQueryPage,
  SettingsAccountPage,
  SettingsAppearancePage,
  SettingsIndexPage,
  SettingsLayout,
  SettingsNotificationsPage,
  SettingsProfilePage,
  SignInPage,
  SignUpPage,
  UsersPage,
  WorkspacesPage,
  WorkspacesTeamPage
} from './pages';
import { RootLayout } from './root-layout';

/**
 * The whole app in one table. Every page is a named component under ./pages, so a route
 * is never an inline arrow and the smoke test can walk the table.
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
            { path: 'overview', element: <OverviewPage /> },
            { path: 'product', element: <ProductPage /> },
            { path: 'product/new', element: <ProductNewPage /> },
            { path: 'product/:productId', element: <ProductDetailPage /> },
            { path: 'users', element: <UsersPage /> },
            { path: 'react-query', element: <ReactQueryPage /> },
            { path: 'kanban', element: <KanbanPage /> },
            { path: 'chat', element: <ChatPage /> },
            { path: 'ai-chat', element: <AiChatPage /> },
            { path: 'notifications', element: <NotificationsPage /> },
            { path: 'profile', element: <ProfilePage /> },
            { path: 'billing', element: <BillingPage /> },
            { path: 'exclusive', element: <ExclusivePage /> },
            {
              path: 'settings',
              element: <SettingsLayout />,
              children: [
                { index: true, element: <SettingsIndexPage /> },
                { path: 'profile', element: <SettingsProfilePage /> },
                { path: 'account', element: <SettingsAccountPage /> },
                { path: 'appearance', element: <SettingsAppearancePage /> },
                { path: 'notifications', element: <SettingsNotificationsPage /> }
              ]
            },
            { path: 'workspaces', element: <WorkspacesPage /> },
            { path: 'workspaces/team', element: <WorkspacesTeamPage /> },
            { path: 'elements/states', element: <ElementsStatesPage /> },
            { path: 'elements/icons', element: <ElementsIconsPage /> },
            { path: 'forms', element: <FormsPage /> },
            { path: 'forms/basic', element: <FormsBasicPage /> },
            { path: 'forms/advanced', element: <FormsAdvancedPage /> },
            { path: 'forms/multi-step', element: <FormsMultiStepPage /> },
            { path: 'forms/sheet-form', element: <FormsSheetPage /> },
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
