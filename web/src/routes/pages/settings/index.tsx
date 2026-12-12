import { Navigate } from 'react-router';

/** `/dashboard/settings` lands on the first section, like the reference kit. */
export function SettingsIndexPage() {
  return <Navigate to='profile' replace />;
}
