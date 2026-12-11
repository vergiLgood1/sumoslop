import { Link, useLocation, useNavigate } from 'react-router';
import { useForm } from '@tanstack/react-form';
import { useState } from 'react';
import { z } from 'zod';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { LoadingButton } from '@/components/ui/loading-button';
import { ApiError } from '@/lib/api-error';
import { useAuth } from '../context';

const schema = z.object({
  email: z.email({ message: 'Email tidak valid' }),
  password: z.string().min(8, { message: 'Minimal 8 karakter' })
});

type FieldErrors = Partial<Record<'email' | 'password', string>>;

function collectFieldErrors(error: unknown): FieldErrors {
  if (!(error instanceof ApiError) || !error.fields) return {};
  const picked: FieldErrors = {};
  if (error.fields.email) picked.email = error.fields.email;
  if (error.fields.password) picked.password = error.fields.password;
  return picked;
}

export function SignInForm() {
  const { signIn } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});

  const from = (location.state as { from?: string } | null)?.from ?? '/dashboard/overview';

  const form = useForm({
    defaultValues: { email: '', password: '' },
    validators: { onSubmit: schema },
    onSubmit: async ({ value }) => {
      setFormError(null);
      setFieldErrors({});
      try {
        await signIn(value.email, value.password);
        navigate(from, { replace: true });
      } catch (error) {
        setFieldErrors(collectFieldErrors(error));
        setFormError(error instanceof ApiError ? error.message : 'Gagal masuk, coba lagi.');
      }
    }
  });

  return (
    <form
      className='space-y-4'
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        event.stopPropagation();
        void form.handleSubmit();
      }}
    >
      <form.Field name='email'>
        {(field) => (
          <div className='space-y-1.5'>
            <Label htmlFor='sign-in-email'>Email</Label>
            <Input
              id='sign-in-email'
              type='email'
              autoComplete='email'
              placeholder='nama@perusahaan.com'
              value={field.state.value}
              onBlur={field.handleBlur}
              onChange={(event) => field.handleChange(event.target.value)}
              aria-invalid={Boolean(fieldErrors.email)}
            />
            {fieldErrors.email && <p className='text-destructive text-xs'>{fieldErrors.email}</p>}
          </div>
        )}
      </form.Field>

      <form.Field name='password'>
        {(field) => (
          <div className='space-y-1.5'>
            <Label htmlFor='sign-in-password'>Kata sandi</Label>
            <Input
              id='sign-in-password'
              type='password'
              autoComplete='current-password'
              placeholder='••••••••'
              value={field.state.value}
              onBlur={field.handleBlur}
              onChange={(event) => field.handleChange(event.target.value)}
              aria-invalid={Boolean(fieldErrors.password)}
            />
            {fieldErrors.password && (
              <p className='text-destructive text-xs'>{fieldErrors.password}</p>
            )}
          </div>
        )}
      </form.Field>

      {formError && (
        <p role='alert' className='text-destructive text-sm'>
          {formError}
        </p>
      )}

      <form.Subscribe selector={(state) => state.isSubmitting}>
        {(isSubmitting) => (
          <LoadingButton type='submit' className='w-full' loading={isSubmitting}>
            Masuk
          </LoadingButton>
        )}
      </form.Subscribe>

      <p className='text-muted-foreground text-center text-sm'>
        Belum punya akun?{' '}
        <Link to='/auth/sign-up' className='text-foreground underline underline-offset-4'>
          Daftar
        </Link>
      </p>
    </form>
  );
}
