import { useMutation } from '@tanstack/react-query';
import { toast } from 'sonner';

import { ApiError } from '@/lib/api-error';
import { useAuth } from '@/features/auth/context';
import { settingsService } from '@/features/settings/api/service';
import { ProfileForm } from '@/features/settings/components/profile-form';
import { SettingsSection } from '@/features/settings/components/settings-section';

export function SettingsProfilePage() {
  const { user, updateUser } = useAuth();

  const save = useMutation({
    mutationFn: settingsService.updateProfile,
    onSuccess: (updated) => {
      // Adopt the saved account so the sidebar and every other reader update at once.
      updateUser(updated);
      toast.success('Profil diperbarui');
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal menyimpan profil');
    }
  });

  return (
    <SettingsSection
      title='Profil'
      description='Ini yang dilihat orang lain tentang Anda di dalam dashboard.'
    >
      <ProfileForm
        user={user}
        isPending={save.isPending}
        errors={save.error instanceof ApiError ? save.error.fields : undefined}
        onSubmit={(input) => save.mutate(input)}
      />
    </SettingsSection>
  );
}
