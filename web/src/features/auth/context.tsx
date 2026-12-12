import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode
} from 'react';

import { apiClient } from '@/lib/api-client';
import { resetSessionAccess, setSessionAccess } from '@/lib/access';

import { fetchSession, login, logout, register, type SignUpInput } from './api/service';
import type { SessionOrganization, SessionPayload, SessionUser } from './api/types';

export type { SessionOrganization, SessionPayload, SessionUser };

export type AuthContextValue = {
  user: SessionUser | null;
  plan: SessionPayload['plan'];
  permissions: string[];
  organization: SessionOrganization | null;
  isLoaded: boolean;
  isSignedIn: boolean;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (input: SignUpInput) => Promise<void>;
  signOut: () => Promise<void>;
  /** Adopt an account the API just returned (a saved profile) without a second boot fetch. */
  updateUser: (user: SessionUser) => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

function applySession(payload: SessionPayload | null) {
  // The nav and any client-side gate read this snapshot; the API stays the authority.
  if (!payload) {
    resetSessionAccess();
    return;
  }
  setSessionAccess({
    role: payload.user.role,
    permissions: payload.permissions,
    plan: payload.plan,
    hasOrg: payload.organization !== null
  });
}

export function AuthProvider({
  children,
  value
}: {
  children: ReactNode;
  /** Test seam: when present, the provider uses it instead of fetching. */
  value?: AuthContextValue;
}) {
  const [payload, setPayload] = useState<SessionPayload | null>(null);
  const [isLoaded, setIsLoaded] = useState(false);

  useEffect(() => {
    if (value) return;

    let active = true;
    fetchSession()
      .then((session) => {
        if (!active) return;
        setPayload(session);
        applySession(session);
      })
      .catch(() => {
        // 401 on boot just means "signed out"; it is not an error state.
        if (!active) return;
        setPayload(null);
        applySession(null);
      })
      .finally(() => {
        if (active) setIsLoaded(true);
      });

    return () => {
      active = false;
    };
  }, [value]);

  useEffect(() => {
    if (value) return;

    apiClient.onUnauthorized(() => {
      setPayload(null);
      setIsLoaded(true);
      applySession(null);
    });
    return () => apiClient.onUnauthorized(null);
  }, [value]);

  const signIn = useCallback(async (email: string, password: string) => {
    const session = await login(email, password);
    setPayload(session);
    setIsLoaded(true);
    applySession(session);
  }, []);

  const signUp = useCallback(async (input: SignUpInput) => {
    const session = await register(input);
    setPayload(session);
    setIsLoaded(true);
    applySession(session);
  }, []);

  const signOut = useCallback(async () => {
    try {
      await logout();
    } catch {
      // Local state must clear even if the server call fails; the cookie is gone either way
      // once it expires, and leaving the UI signed in would be worse.
    }
    setPayload(null);
    setIsLoaded(true);
    applySession(null);
  }, []);

  const updateUser = useCallback((user: SessionUser) => {
    // The profile endpoint already returned the fresh account; adopting it keeps the
    // sidebar and any other reader in step without a second session fetch.
    setPayload((current) => (current ? { ...current, user } : current));
  }, []);

  const provided = useMemo<AuthContextValue>(
    () => ({
      user: payload?.user ?? null,
      plan: payload?.plan ?? 'free',
      permissions: payload?.permissions ?? [],
      organization: payload?.organization ?? null,
      isLoaded: value ? value.isLoaded : isLoaded,
      isSignedIn: value ? value.isSignedIn : Boolean(payload?.user),
      signIn,
      signUp,
      signOut,
      updateUser
    }),
    [payload, isLoaded, value, signIn, signUp, signOut, updateUser]
  );

  return <AuthContext.Provider value={value ?? provided}>{children}</AuthContext.Provider>;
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
