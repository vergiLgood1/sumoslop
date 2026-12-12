import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { toast } from 'sonner';

import { ApiError } from '@/lib/api-error';
import { settingsService } from '@/features/settings/api/service';
import { PasswordForm } from '@/features/settings/components/password-form';
import { SettingsSection } from '@/features/settings/components/settings-section';

export function SettingsAccountPage() {
  // Bumping this remounts the form, which is how it clears after a successful change.
  const [attempt, setAttempt] = useState(0);

  const change = useMutation({
    mutationFn: settingsService.changePassword,
    onSuccess: () => {
      toast.success('Kata sandi diperbarui. Sesi di perangkat lain sudah keluar.');
      setAttempt((current) => current + 1);
    },
    onError: (error) => {
      // Wrong current password and too-short new password both arrive as 422 field errors,
      // so the notice stays next to the offending input instead of in a toast.
      if (!(error instanceof ApiError && error.fields)) {
        toast.error(error instanceof ApiError ? error.message : 'Gagal mengubah kata sandi');
      }
    }
  });

  return (
    <SettingsSection
      title='Akun'
      description='Ganti kata sandi. Setelah berhasil, sesi di perangkat lain ikut keluar.'
    >
      <PasswordForm
        key={attempt}
        isPending={change.isPending}
        errors={change.error instanceof ApiError ? change.error.fields : undefined}
        onSubmit={(input) => change.mutate(input)}
      />
    </SettingsSection>
  );
}
