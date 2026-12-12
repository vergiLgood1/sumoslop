import { useEffect, useMemo, useState } from 'react';

import type { SessionUser } from '@/features/auth/api/types';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

import type { ProfileInput } from '../api/types';

export type ProfileFormProps = {
  user: SessionUser | null;
  onSubmit: (input: ProfileInput) => void;
  isPending?: boolean;
  /** Field errors from a 422, keyed by the request body's own field names. */
  errors?: Record<string, string>;
};

/**
 * Editable name and avatar URL against `PATCH /me`. The API accepts either field on
 * its own, so only what actually changed is sent; email is read-only because the API
 * has no endpoint to change it.
 */
export function ProfileForm({ user, onSubmit, isPending, errors }: ProfileFormProps) {
  const [name, setName] = useState(user?.name ?? '');
  const [imageUrl, setImageUrl] = useState(user?.imageUrl ?? '');

  // The account can arrive after the first paint (the shell fetches it), so reseed then.
  useEffect(() => {
    setName(user?.name ?? '');
    setImageUrl(user?.imageUrl ?? '');
  }, [user?.id, user?.name, user?.imageUrl]);

  const input = useMemo<ProfileInput>(() => {
    const next: ProfileInput = {};
    if (name !== (user?.name ?? '')) next.name = name;
    if (imageUrl !== (user?.imageUrl ?? '')) next.image_url = imageUrl;
    return next;
  }, [name, imageUrl, user?.name, user?.imageUrl]);

  const dirty = Object.keys(input).length > 0;

  return (
    <form
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        if (dirty) onSubmit(input);
      }}
    >
      <FieldGroup>
        <Field>
          <FieldLabel htmlFor='profile-name'>Nama</FieldLabel>
          <Input
            id='profile-name'
            value={name}
            autoComplete='name'
            onChange={(event) => setName(event.target.value)}
          />
          <FieldError errors={errors?.name ? [{ message: errors.name }] : undefined} />
        </Field>

        <Field>
          <FieldLabel htmlFor='profile-email'>Email</FieldLabel>
          <Input id='profile-email' value={user?.email ?? ''} readOnly disabled />
          <FieldDescription>Email dipakai untuk masuk dan tidak bisa diubah di sini.</FieldDescription>
        </Field>

        <Field>
          <FieldLabel htmlFor='profile-image'>URL foto</FieldLabel>
          <Input
            id='profile-image'
            value={imageUrl}
            inputMode='url'
            placeholder='https://'
            autoComplete='url'
            onChange={(event) => setImageUrl(event.target.value)}
          />
          <FieldDescription>Kosongkan untuk memakai inisial nama.</FieldDescription>
          <FieldError errors={errors?.image_url ? [{ message: errors.image_url }] : undefined} />
        </Field>

        <div>
          <Button type='submit' disabled={!dirty || isPending}>
            {isPending ? 'Menyimpan…' : 'Simpan profil'}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
