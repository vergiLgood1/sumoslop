import type {
  SessionOrganization,
  SessionPayload,
  SessionUser,
  WireSession,
  WireUser
} from './types';

export function toSessionUser(user: WireUser): SessionUser {
  return {
    id: user.id,
    name: user.name,
    email: user.email,
    imageUrl: user.image_url ?? undefined,
    role: user.role === 'admin' ? 'admin' : 'user',
    status: user.status === 'suspended' ? 'suspended' : 'active'
  };
}

export function toOrganization(org: WireSession['organization']): SessionOrganization | null {
  if (!org) return null;
  return { id: org.id, name: org.name, slug: org.slug };
}

export function toSession(wire: WireSession): SessionPayload {
  return {
    user: toSessionUser(wire.user),
    // The API only ships `free` today; anything unrecognised is treated as free rather
    // than unlocking pro-only UI by accident.
    plan: wire.plan === 'pro' ? 'pro' : 'free',
    permissions: Array.isArray(wire.permissions) ? wire.permissions : [],
    organization: toOrganization(wire.organization)
  };
}
