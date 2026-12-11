import type { CSSProperties } from 'react';
import { Outlet } from 'react-router';

import KBar from '@/components/kbar';
import AppSidebar from '@/components/layout/app-sidebar';
import Header from '@/components/layout/header';
import { InfoSidebar } from '@/components/layout/info-sidebar';
import { InfobarProvider } from '@/components/ui/infobar';
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar';
import { RequireAuth } from '@/features/auth/components/require-auth';

const SIDEBAR_OPEN_KEY = 'sumoslop.sidebar.open';

function initialSidebarOpen() {
  try {
    return localStorage.getItem(SIDEBAR_OPEN_KEY) !== 'false';
  } catch {
    return true;
  }
}

export function DashboardLayout() {
  return (
    <RequireAuth>
      <KBar>
        {/* Fixed-height shell: the page is an inset panel with a single scroller. */}
        <SidebarProvider
          defaultOpen={initialSidebarOpen()}
          className='h-dvh'
          style={{ '--sidebar-width-icon': '2.375rem' } as CSSProperties}
        >
          <a
            href='#main-content'
            className='bg-background ring-ring sr-only rounded-md px-3 py-2 text-sm font-medium shadow focus:not-sr-only focus:absolute focus:top-2 focus:start-2 focus:z-50 focus:ring-2'
          >
            Lewati ke konten
          </a>
          <AppSidebar />
          <SidebarInset
            id='main-content'
            tabIndex={-1}
            className='md:ring-foreground/10 min-h-0 min-w-0 overflow-hidden outline-none md:ring-1 md:peer-data-[variant=inset]:peer-data-[state=collapsed]:ml-0.5'
          >
            <Header />
            <InfobarProvider defaultOpen={false} className='min-h-0'>
              <div
                data-slot='page-scroller'
                className='flex min-h-0 min-w-0 flex-1 flex-col overflow-x-hidden overflow-y-auto'
              >
                <Outlet />
              </div>
              <InfoSidebar side='right' />
            </InfobarProvider>
          </SidebarInset>
        </SidebarProvider>
      </KBar>
    </RequireAuth>
  );
}
