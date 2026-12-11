import { Navigate } from 'react-router';

import { SignInForm } from '@/features/auth/components/sign-in-form';
import { useAuth } from '@/features/auth/context';
import { AuthShell } from './auth-shell';

export function SignInPage() {
  const { isLoaded, isSignedIn } = useAuth();

  if (isLoaded && isSignedIn) return <Navigate to='/dashboard/overview' replace />;

  return (
    <AuthShell title='Masuk' subtitle='Gunakan email dan kata sandi akun Sumoslop kamu.'>
      <SignInForm />
    </AuthShell>
  );
}
