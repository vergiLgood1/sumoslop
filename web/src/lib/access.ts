import { useSyncExternalStore } from 'react';

/**
 * Client-side view of the signed-in session's access. The API owns the truth: this is
 * only what the session payload said, used for navigation visibility. Every guarded
 * route and every mutation is still checked server-side.
 */
export type SessionAccess = {
  role: 'user' | 'admin' | null;
  permissions: string[];
  plan: string | null;
  hasOrg: boolean;
};

const EMPTY: SessionAccess = {
  role: null,
  permissions: [],
  plan: null,
  hasOrg: true
};

let current: SessionAccess = EMPTY;
const listeners = new Set<() => void>();

function emit() {
  for (const listener of listeners) listener();
}

/** Replace the access snapshot after a login, session restore, or logout. */
export function setSessionAccess(next: Partial<SessionAccess>) {
  current = { ...EMPTY, ...next };
  emit();
}

/** Clear the snapshot on logout. */
export function resetSessionAccess() {
  current = EMPTY;
  emit();
}

export function getSessionAccess(): SessionAccess {
  return current;
}

export function hasPermission(permission: string): boolean {
  return current.permissions.includes(permission);
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function useSessionAccess(): SessionAccess {
  return useSyncExternalStore(subscribe, getSessionAccess, getSessionAccess);
}
