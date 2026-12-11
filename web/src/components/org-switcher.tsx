import { Icons } from '@/components/icons';
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar
} from '@/components/ui/sidebar';
import { useAuth } from '@/features/auth/context';

/**
 * The API currently exposes one synthetic personal organization per account, so there is
 * nothing to switch between. This renders that organization and keeps the shape the
 * sidebar expects; real multi-org switching lands with the backend support for it.
 */
export function OrgSwitcher() {
  const { state } = useSidebar();
  const { organization, user } = useAuth();

  const hidden = state === 'collapsed';
  const labelClass = `grid flex-1 text-left text-sm leading-tight transition-all duration-200 ease-in-out ${
    hidden ? 'invisible max-w-0 overflow-hidden opacity-0' : 'visible max-w-full opacity-100'
  }`;

  return (
    <SidebarMenu>
      <SidebarMenuItem>
        <SidebarMenuButton size='lg' tooltip={organization?.name ?? 'Personal'}>
          <div className='bg-sidebar-primary text-sidebar-primary-foreground flex aspect-square size-8 shrink-0 items-center justify-center overflow-hidden rounded-lg'>
            <Icons.galleryVerticalEnd className='size-4' />
          </div>
          <div className={labelClass}>
            <span className='truncate font-medium'>{organization?.name ?? 'Personal'}</span>
            <span className='text-muted-foreground truncate text-xs'>
              {user?.role === 'admin' ? 'Admin' : 'Member'}
            </span>
          </div>
        </SidebarMenuButton>
      </SidebarMenuItem>
    </SidebarMenu>
  );
}
