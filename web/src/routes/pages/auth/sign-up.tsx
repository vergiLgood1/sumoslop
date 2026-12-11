import { Navigate } from 'react-router';

import { SignUpForm } from '@/features/auth/components/sign-up-form';
import { useAuth } from '@/features/auth/context';
import { AuthShell } from './auth-shell';

export function SignUpPage() {
  const { isLoaded, isSignedIn } = useAuth();

  if (isLoaded && isSignedIn) return <Navigate to='/dashboard/overview' replace />;

  return (
    <AuthShell title='Buat akun' subtitle='Cukup satu menit, langsung dapat wallet dan dashboard.'>
      <SignUpForm />
    </AuthShell>
  );
}
