import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

import type { PasswordInput } from '../api/types';

export type PasswordFormProps = {
  onSubmit: (input: PasswordInput) => void;
  isPending?: boolean;
  /** Field errors from a 422, keyed by `old_password` / `new_password`. */
  errors?: Record<string, string>;
};

const MIN_LENGTH = 8;

/**
 * Changes the password through `POST /me/password`. The confirmation field never
 * leaves the browser: a mistyped match is caught before the request goes out, and the
 * API's own errors (wrong current password, too short) are rendered per field.
 */
export function PasswordForm({ onSubmit, isPending, errors }: PasswordFormProps) {
  const [oldPassword, setOldPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [localError, setLocalError] = useState<string | null>(null);

  function handleSubmit(event: React.FormEvent) {
    event.preventDefault();

    if (newPassword.length < MIN_LENGTH) {
      setLocalError(`Kata sandi baru minimal ${MIN_LENGTH} karakter.`);
      return;
    }
    if (newPassword !== confirm) {
      setLocalError('Kata sandi baru dan ulangannya tidak sama.');
      return;
    }

    setLocalError(null);
    onSubmit({ old_password: oldPassword, new_password: newPassword });
  }

  return (
    <form noValidate onSubmit={handleSubmit}>
      <FieldGroup>
        <Field>
          <FieldLabel htmlFor='password-old'>Kata sandi lama</FieldLabel>
          <Input
            id='password-old'
            type='password'
            value={oldPassword}
            autoComplete='current-password'
            onChange={(event) => setOldPassword(event.target.value)}
          />
          <FieldError errors={errors?.old_password ? [{ message: errors.old_password }] : undefined} />
        </Field>

        <Field>
          <FieldLabel htmlFor='password-new'>Kata sandi baru</FieldLabel>
          <Input
            id='password-new'
            type='password'
            value={newPassword}
            autoComplete='new-password'
            onChange={(event) => setNewPassword(event.target.value)}
          />
          <FieldError
            errors={
              localError
                ? [{ message: localError }]
                : errors?.new_password
                  ? [{ message: errors.new_password }]
                  : undefined
            }
          />
        </Field>

        <Field>
          <FieldLabel htmlFor='password-confirm'>Ulangi kata sandi baru</FieldLabel>
          <Input
            id='password-confirm'
            type='password'
            value={confirm}
            autoComplete='new-password'
            onChange={(event) => setConfirm(event.target.value)}
          />
        </Field>

        <div>
          <Button type='submit' disabled={isPending}>
            {isPending ? 'Menyimpan…' : 'Simpan kata sandi'}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
