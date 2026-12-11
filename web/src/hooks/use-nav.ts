import { useMemo } from 'react';

import { useSessionAccess } from '@/lib/access';
import type { NavGroup, NavItem } from '@/types';

/**
 * Navigation visibility. This is UX only: it decides what the sidebar draws. Every
 * guarded route and every mutation is still enforced by the API.
 *
 * The access snapshot comes from the session payload (role, permissions, plan), so the
 * rules here are the same rules the shell describes, not a second source of truth.
 */

type AccessContext = {
  permissions: string[];
  role: string | undefined;
  plan: string | undefined;
  hasOrg: boolean;
};

function canSee(item: NavItem, access: AccessContext): boolean {
  const rule = item.access;
  if (!rule) return true;

  if (rule.requireOrg && !access.hasOrg) return false;

  // Permission, role, and org-scoped rules only make sense inside an organization.
  if (rule.permission) {
    if (!access.hasOrg) return false;
    if (!access.permissions.includes(rule.permission)) return false;
  }

  if (rule.role) {
    if (!access.hasOrg) return false;
    if (access.role !== rule.role) return false;
  }

  if (rule.plan && rule.plan !== access.plan) return false;

  // The session payload carries no feature flags yet, so a feature-gated item is hidden
  // rather than shown and then refused by the API.
  if (rule.feature) return false;

  return true;
}

export function useFilteredNavItems(items: NavItem[]): NavItem[] {
  const access = useSessionAccess();

  const context = useMemo<AccessContext>(
    () => ({
      permissions: access.permissions,
      role: access.role ?? undefined,
      plan: access.plan ?? undefined,
      hasOrg: access.hasOrg
    }),
    [access.permissions, access.role, access.plan, access.hasOrg]
  );

  return useMemo(
    () =>
      items
        .filter((item) => canSee(item, context))
        .map((item) =>
          item.items && item.items.length > 0
            ? { ...item, items: item.items.filter((child) => canSee(child, context)) }
            : item
        ),
    [items, context]
  );
}

export function useFilteredNavGroups(groups: NavGroup[]): NavGroup[] {
  const allItems = useMemo(() => groups.flatMap((group) => group.items), [groups]);
  const filteredItems = useFilteredNavItems(allItems);

  return useMemo(() => {
    const byTitle = new Map(filteredItems.map((item) => [item.title, item]));
    return groups
      .map((group) => ({
        ...group,
        items: group.items
          .map((item) => byTitle.get(item.title))
          .filter((item): item is NavItem => Boolean(item))
      }))
      .filter((group) => group.items.length > 0);
  }, [groups, filteredItems]);
}

/** The sidebar and the command bar both read the same filtered groups. */
export function useNav(groups: NavGroup[]): NavGroup[] {
  return useFilteredNavGroups(groups);
}
