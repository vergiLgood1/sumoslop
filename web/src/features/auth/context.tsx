import { createContext, useContext, useMemo, type ReactNode } from 'react';

/**
 * Placeholder auth surface. Task 4 replaces the provider body with the real session
 * fetch; the hooks and types below are the contract the shell is already written
 * against, so nothing in the layout has to change when it lands.
 */
export type SessionUser = {
  id: string;
  name: string;
  email: string;
  imageUrl?: string;
  role: 'user' | 'admin';
  status: 'active' | 'suspended';
};

export type SessionOrganization = {
  id: string;
  name: string;
  slug: string;
};

export type SessionPayload = {
  user: SessionUser;
  plan: 'free' | 'pro';
  permissions: string[];
  organization: SessionOrganization | null;
};

export type AuthContextValue = {
  user: SessionUser | null;
  plan: SessionPayload['plan'];
  permissions: string[];
  organization: SessionOrganization | null;
  isLoaded: boolean;
  isSignedIn: boolean;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (input: { email: string; name: string; password: string }) => Promise<void>;
  signOut: () => Promise<void>;
};

const SIGNED_OUT: AuthContextValue = {
  user: null,
  plan: 'free',
  permissions: [],
  organization: null,
  isLoaded: true,
  isSignedIn: false,
  signIn: async () => {
    throw new Error('AuthProvider is not wired yet');
  },
  signUp: async () => {
    throw new Error('AuthProvider is not wired yet');
  },
  signOut: async () => {}
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({
  children,
  value
}: {
  children: ReactNode;
  /** Only tests pass this. Production uses the provider's own state. */
  value?: AuthContextValue;
}) {
  const resolved = useMemo(() => value ?? SIGNED_OUT, [value]);
  return <AuthContext.Provider value={resolved}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside <AuthProvider>');
  return ctx;
}

export function useUser(): SessionUser | null {
  return useAuth().user;
}

export function useSession(): SessionPayload | null {
  const { user, plan, permissions, organization, isLoaded } = useAuth();
  if (!isLoaded || !user) return null;
  return { user, plan, permissions, organization };
}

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
  if (!isLoaded) return null;
  const roleOk = !role || user?.role === role;
  const permissionOk = !permission || permissions.includes(permission);
  return roleOk && permissionOk ? <>{children}</> : <>{fallback}</>;
}
