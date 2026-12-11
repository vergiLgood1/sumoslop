import { apiClient } from '@/lib/api-client';

import { toSession } from './mapper';
import type { SessionPayload, WireSession } from './types';

export type SignUpInput = {
  email: string;
  name: string;
  password: string;
};

/** Boot call: restores the session from the HttpOnly cookie. */
export async function fetchSession(): Promise<SessionPayload> {
  const envelope = await apiClient.get<WireSession>('/auth/session');
  return toSession(envelope.data);
}

export async function login(email: string, password: string): Promise<SessionPayload> {
  const envelope = await apiClient.post<WireSession>('/auth/login', { email, password });
  return toSession(envelope.data);
}

export async function register(input: SignUpInput): Promise<SessionPayload> {
  const envelope = await apiClient.post<WireSession>('/auth/register', input);
  return toSession(envelope.data);
}

export async function logout(): Promise<void> {
  await apiClient.post('/auth/logout');
}
