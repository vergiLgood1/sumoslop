import { Navigate, RouterProvider, createBrowserRouter } from 'react-router';

import { SignInPage } from '@/routes/pages/auth/sign-in';
import { SignUpPage } from '@/routes/pages/auth/sign-up';
import { DashboardLayout } from '@/routes/dashboard-layout';
import { RootLayout } from '@/routes/root-layout';

function Placeholder({ title }: { title: string }) {
  return (
    <div className='flex flex-1 flex-col gap-2 p-6'>
      <h1 className='text-2xl font-semibold tracking-tight'>{title}</h1>
      <p className='text-muted-foreground text-sm'>Halaman ini menyusul di task berikutnya.</p>
    </div>
  );
}

const router = createBrowserRouter([
  {
    element: <RootLayout />,
    children: [
      {
        path: '/',
        element: <Navigate to='/dashboard/overview' replace />
      },
      { path: '/auth/sign-in', element: <SignInPage /> },
      { path: '/auth/sign-up', element: <SignUpPage /> },
      {
        path: '/dashboard',
        element: <DashboardLayout />,
        children: [
          { index: true, element: <Navigate to='/dashboard/overview' replace /> },
          { path: 'overview', element: <Placeholder title='Dashboard' /> },
          { path: '*', element: <Placeholder title='Halaman tidak ditemukan' /> }
        ]
      }
    ]
  }
]);

export function App() {
  return <RouterProvider router={router} />;
}
