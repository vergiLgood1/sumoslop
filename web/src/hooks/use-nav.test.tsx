import { act, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, describe, expect, it } from 'vitest';

import type { NavGroup } from '@/types';
import { navGroups } from '@/config/nav-config';
import { resetSessionAccess, setSessionAccess } from '@/lib/access';
import { useNav } from './use-nav';

const groups: NavGroup[] = [
  {
    label: 'Overview',
    items: [
      { title: 'Dashboard', url: '/dashboard/overview' },
      {
        title: 'Pro',
        url: '#',
        items: [{ title: 'Exclusive', url: '/dashboard/exclusive', access: { plan: 'pro' } }]
      },
      { title: 'Users', url: '/dashboard/users', access: { role: 'admin' } }
    ]
  }
];

function wrapper({ children }: { children: ReactNode }) {
  return <>{children}</>;
}

const paths = (result: NavGroup[]) =>
  result.flatMap((group) => group.items.flatMap((item) => [item.url, ...(item.items ?? []).map((child) => child.url)]));

afterEach(() => {
  act(() => resetSessionAccess());
});

describe('useNav', () => {
  it('hides pro-only items for free plan', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));

    const { result } = renderHook(() => useNav(groups), { wrapper });

    expect(paths(result.current)).not.toContain('/dashboard/exclusive');
    expect(paths(result.current)).toContain('/dashboard/overview');
  });

  it('shows pro-only items for pro plan', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'pro' }));

    const { result } = renderHook(() => useNav(groups), { wrapper });

    expect(paths(result.current)).toContain('/dashboard/exclusive');
  });

  it('hides admin-only items from regular users', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'pro' }));

    const { result } = renderHook(() => useNav(groups), { wrapper });

    expect(paths(result.current)).not.toContain('/dashboard/users');
  });

  it('shows admin-only items to admins', () => {
    act(() => setSessionAccess({ role: 'admin', permissions: ['admin:all'], plan: 'free' }));

    const { result } = renderHook(() => useNav(groups), { wrapper });

    expect(paths(result.current)).toContain('/dashboard/users');
  });

  it('drops groups that have no visible items left', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));

    const empty: NavGroup[] = [
      { label: 'Admin', items: [{ title: 'Users', url: '/dashboard/users', access: { role: 'admin' } }] }
    ];
    const { result } = renderHook(() => useNav(empty), { wrapper });

    expect(result.current).toEqual([]);
  });

  it('shows AI and API services under Services for regular users', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));

    const { result } = renderHook(() => useNav(navGroups), { wrapper });
    const services = result.current.find((group) => group.label === 'Services');
    expect(services?.items.map((item) => [item.title, item.url])).toEqual([
      ['Chat', '/dashboard/chat'],
      ['AI', '#'],
      ['Apps (Services)', '#'],
      ['API Services', '/dashboard/ai/api-keys'],
      ['Managed Payment', '/dashboard/managed-payment'],
      ['Security Advisor', '#'],
      ['Cloud Payments', '#']
    ]);
    const ai = services?.items.find((item) => item.title === 'AI');
    expect(ai?.items?.map((item) => [item.title, item.url])).toEqual([
      ['Models', '/dashboard/ai/models'],
      ['Playground', '/dashboard/ai/playground'],
      ['Usage', '/dashboard/ai/usage']
    ]);
    expect(paths(result.current)).toContain('/dashboard/overview');
  });

  it('keeps disabled menu items visible but inactive', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));

    const { result } = renderHook(() => useNav(navGroups), { wrapper });
    const allItems = result.current.flatMap((group) => group.items);
    const learn = allItems.find((item) => item.title === 'Learn');
    expect(learn?.disabled).toBe(true);
    expect(learn?.url).toBe('#');
    const chat = allItems.find((item) => item.title === 'Chat');
    expect(chat?.disabled).toBeUndefined();
    expect(chat?.url).toBe('/dashboard/chat');
  });

  it('shows Pods deployments and templates under Infrastructure', () => {
    act(() => setSessionAccess({ role: 'user', plan: 'free' }));

    const { result } = renderHook(() => useNav(navGroups), { wrapper });
    const infrastructure = result.current.find((group) => group.label === 'Infrastructure');
    const pods = infrastructure?.items.find((item) => item.title === 'Pods');
    expect(pods?.items?.map((item) => [item.title, item.url, item.icon])).toEqual([
      ['Deployments', '/dashboard/containers', 'box'],
      ['Templates', '/dashboard/containers/templates', 'box']
    ]);
    expect(paths(result.current)).toContain('/dashboard/containers');
  });
});
