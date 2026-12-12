import { Outlet } from 'react-router';

import PageContainer from '@/components/layout/page-container';
import { SettingsNav } from '@/features/settings/components/settings-nav';

/** Two columns on desktop (section list beside the form), a tab row above it on mobile. */
export function SettingsLayout() {
  return (
    <PageContainer
      pageTitle='Pengaturan'
      pageDescription='Kelola profil, keamanan akun, tampilan, dan notifikasi.'
    >
      <div className='flex flex-col gap-6 lg:flex-row lg:gap-10'>
        <aside className='lg:sticky lg:top-4 lg:w-56 lg:shrink-0 lg:self-start'>
          <SettingsNav />
        </aside>
        <div className='min-w-0 flex-1'>
          <Outlet />
        </div>
      </div>
    </PageContainer>
  );
}
