import { NavLink } from 'react-router';

import { Icons } from '@/components/icons';
import { cn } from '@/lib/utils';

export const SETTINGS_SECTIONS = [
  { title: 'Profil', url: '/dashboard/settings/profile', icon: Icons.user },
  { title: 'Akun', url: '/dashboard/settings/account', icon: Icons.lock },
  { title: 'Tampilan', url: '/dashboard/settings/appearance', icon: Icons.palette },
  { title: 'Notifikasi', url: '/dashboard/settings/notifications', icon: Icons.notification }
] as const;

/**
 * Vertical list beside the form on desktop, a scrollable row of tabs above it on
 * smaller screens. NavLink marks the current section with aria-current="page".
 */
export function SettingsNav() {
  return (
    <nav
      aria-label='Pengaturan'
      className='no-scrollbar -mx-4 flex gap-1 overflow-x-auto px-4 lg:mx-0 lg:flex-col lg:overflow-visible lg:px-0'
    >
      {SETTINGS_SECTIONS.map(({ title, url, icon: Icon }) => (
        <NavLink
          key={url}
          to={url}
          className={({ isActive }) =>
            cn(
              'focus-visible:ring-ring/50 flex h-9 shrink-0 items-center gap-2 rounded-lg px-3 text-sm whitespace-nowrap transition-colors outline-none focus-visible:ring-3',
              isActive
                ? 'bg-muted text-foreground font-medium'
                : 'text-muted-foreground hover:bg-muted/50 hover:text-foreground'
            )
          }
        >
          <Icon className='size-4' />
          {title}
        </NavLink>
      ))}
    </nav>
  );
}
