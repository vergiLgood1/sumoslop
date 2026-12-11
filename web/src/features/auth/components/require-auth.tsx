import type { ReactNode } from 'react';
import { Navigate, useLocation } from 'react-router';

import { useAuth } from '../context';

/**
 * Gate for signed-in routes. While the session is still loading it renders a neutral
 * placeholder instead of redirecting, so a page reload never flashes the sign-in screen
 * on a valid session.
 */
export function RequireAuth({ children }: { children: ReactNode }) {
  const { isLoaded, isSignedIn } = useAuth();
  const location = useLocation();

  if (!isLoaded) {
    return (
      <div className='flex h-dvh items-center justify-center'>
        <div className='text-muted-foreground text-sm'>Memuat sesi…</div>
      </div>
    );
  }

  if (!isSignedIn) {
    return <Navigate to='/auth/sign-in' replace state={{ from: location.pathname }} />;
  }

  return <>{children}</>;
}
