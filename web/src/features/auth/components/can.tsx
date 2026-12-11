import type { ReactNode } from 'react';

import { useAuth, type SessionUser } from '../context';

/**
 * Renders children only when the signed-in account matches. This is a display helper:
 * the API refuses the request anyway, so a forged role here buys nothing.
 */
export function Can({
  role,
  permission,
  fallback = null,
  children
}: {
  role?: SessionUser['role'];
  permission?: string;
  fallback?: ReactNode;
  children: ReactNode;
}) {
  const { user, permissions, isLoaded } = useAuth();
  if (!isLoaded) return <>{fallback}</>;

  const roleOk = !role || user?.role === role;
  const permissionOk = !permission || permissions.includes(permission);

  return roleOk && permissionOk ? <>{children}</> : <>{fallback}</>;
}
