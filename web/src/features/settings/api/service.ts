import { toSessionUser } from '@/features/auth/api/mapper';
import type { SessionUser, WireUser } from '@/features/auth/api/types';
import { apiClient } from '@/lib/api-client';

import type { PasswordInput, ProfileInput } from './types';

export const settingsService = {
  /** PATCH /me returns the account as it now stands, so the shell can adopt it. */
  async updateProfile(input: ProfileInput): Promise<SessionUser> {
    const envelope = await apiClient.patch<WireUser>('/me', input);
    return toSessionUser(envelope.data);
  },

  /** POST /me/password answers 204 and keeps the caller's own session alive. */
  async changePassword(input: PasswordInput): Promise<void> {
    await apiClient.post<null>('/me/password', input);
  }
};
