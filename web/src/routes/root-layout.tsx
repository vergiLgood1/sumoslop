import { Outlet } from 'react-router';

import Providers from '@/components/layout/providers';
import { DEFAULT_THEME } from '@/components/themes/theme.config';
import ThemeProvider from '@/components/themes/theme-provider';
import { Toaster } from '@/components/ui/sonner';
import type { AuthContextValue } from '@/features/auth/context';

export function RootLayout({ authValue }: { authValue?: AuthContextValue }) {
  return (
    <Providers activeThemeValue={DEFAULT_THEME} authValue={authValue}>
      <ThemeProvider attribute='class' defaultTheme='system' enableSystem disableTransitionOnChange>
        <div className='bg-background overflow-x-hidden overscroll-none font-sans antialiased'>
          <Outlet />
        </div>
        <Toaster />
      </ThemeProvider>
    </Providers>
  );
}
