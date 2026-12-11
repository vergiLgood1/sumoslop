import { Link, useNavigate } from 'react-router';
import { useForm } from '@tanstack/react-form';
import { useState } from 'react';
import { z } from 'zod';

import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { LoadingButton } from '@/components/ui/loading-button';
import { ApiError } from '@/lib/api-error';
import { useAuth } from '../context';

const schema = z.object({
  name: z.string().min(2, { message: 'Minimal 2 karakter' }).max(120),
  email: z.email({ message: 'Email tidak valid' }),
  password: z.string().min(8, { message: 'Minimal 8 karakter' })
});

type FieldErrors = Partial<Record<'name' | 'email' | 'password', string>>;

function collectFieldErrors(error: unknown): FieldErrors {
  if (!(error instanceof ApiError) || !error.fields) return {};
  const picked: FieldErrors = {};
  if (error.fields.name) picked.name = error.fields.name;
  if (error.fields.email) picked.email = error.fields.email;
  if (error.fields.password) picked.password = error.fields.password;
  return picked;
}

export function SignUpForm() {
  const { signUp } = useAuth();
  const navigate = useNavigate();
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});

  const form = useForm({
    defaultValues: { name: '', email: '', password: '' },
    validators: { onSubmit: schema },
    onSubmit: async ({ value }) => {
      setFormError(null);
      setFieldErrors({});
      try {
        await signUp(value);
        navigate('/dashboard/overview', { replace: true });
      } catch (error) {
        setFieldErrors(collectFieldErrors(error));
        setFormError(error instanceof ApiError ? error.message : 'Gagal mendaftar, coba lagi.');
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
      <form.Field name='name'>
        {(field) => (
          <div className='space-y-1.5'>
            <Label htmlFor='sign-up-name'>Nama</Label>
            <Input
              id='sign-up-name'
              autoComplete='name'
              placeholder='Nama lengkap'
              value={field.state.value}
              onBlur={field.handleBlur}
              onChange={(event) => field.handleChange(event.target.value)}
              aria-invalid={Boolean(fieldErrors.name)}
            />
            {fieldErrors.name && <p className='text-destructive text-xs'>{fieldErrors.name}</p>}
          </div>
        )}
      </form.Field>

      <form.Field name='email'>
        {(field) => (
          <div className='space-y-1.5'>
            <Label htmlFor='sign-up-email'>Email</Label>
            <Input
              id='sign-up-email'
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
            <Label htmlFor='sign-up-password'>Kata sandi</Label>
            <Input
              id='sign-up-password'
              type='password'
              autoComplete='new-password'
              placeholder='Minimal 8 karakter'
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
            Buat akun
          </LoadingButton>
        )}
      </form.Subscribe>

      <p className='text-muted-foreground text-center text-sm'>
        Sudah punya akun?{' '}
        <Link to='/auth/sign-in' className='text-foreground underline underline-offset-4'>
          Masuk
        </Link>
      </p>
    </form>
  );
}
