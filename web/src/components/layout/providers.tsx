import type React from 'react';

import { AuthProvider, type AuthContextValue } from '@/features/auth/context';

import { ActiveThemeProvider } from '../themes/active-theme';
import QueryProvider from './query-provider';

export default function Providers({
  activeThemeValue,
  authValue,
  children
}: {
  activeThemeValue: string;
  authValue?: AuthContextValue;
  children: React.ReactNode;
}) {
  return (
    <ActiveThemeProvider initialTheme={activeThemeValue}>
      <QueryProvider>
        <AuthProvider value={authValue}>{children}</AuthProvider>
      </QueryProvider>
    </ActiveThemeProvider>
  );
}
