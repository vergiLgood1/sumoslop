import { useForm } from '@tanstack/react-form';
import { Link } from 'react-router';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { LoadingButton } from '@/components/ui/loading-button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';

import { categoryOptions } from '../constants/product-options';
import { productSchema, type ProductFormValues } from '../schemas/product';
import type { Product, ProductInput } from '../api/types';

export function ProductForm({
  product,
  submitLabel,
  onSubmit,
  error,
  fieldErrors
}: {
  product?: Product;
  submitLabel: string;
  onSubmit: (input: ProductInput) => Promise<void>;
  error?: string | null;
  fieldErrors?: Record<string, string>;
}) {
  const form = useForm({
    defaultValues: {
      name: product?.name ?? '',
      category: product?.category ?? '',
      price: product?.price ?? 0,
      description: product?.description ?? '',
      photo_url: product?.photo_url ?? ''
    } satisfies ProductFormValues,
    validators: { onSubmit: productSchema },
    onSubmit: async ({ value }) => {
      await onSubmit({
        name: value.name.trim(),
        category: value.category,
        price: value.price,
        description: value.description.trim(),
        photo_url: value.photo_url.trim()
      });
    }
  });

  const serverErrors = fieldErrors ?? {};

  return (
    <Card>
      <CardContent className='pt-6'>
        <form
          className='space-y-5'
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
                <Label htmlFor='product-name'>Nama</Label>
                <Input
                  id='product-name'
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={(event) => field.handleChange(event.target.value)}
                  aria-invalid={Boolean(serverErrors.name)}
                />
                {serverErrors.name && (
                  <p className='text-destructive text-xs'>{serverErrors.name}</p>
                )}
              </div>
            )}
          </form.Field>

          <div className='grid gap-4 sm:grid-cols-2'>
            <form.Field name='category'>
              {(field) => (
                <div className='space-y-1.5'>
                  <Label htmlFor='product-category'>Kategori</Label>
                  <Select
                    value={field.state.value}
                    onValueChange={(value) => field.handleChange(String(value))}
                  >
                    <SelectTrigger id='product-category' className='w-full'>
                      <SelectValue placeholder='Pilih kategori' />
                    </SelectTrigger>
                    <SelectContent>
                      {categoryOptions.map((option) => (
                        <SelectItem key={option.value} value={option.value}>
                          {option.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  {serverErrors.category && (
                    <p className='text-destructive text-xs'>{serverErrors.category}</p>
                  )}
                </div>
              )}
            </form.Field>

            <form.Field name='price'>
              {(field) => (
                <div className='space-y-1.5'>
                  <Label htmlFor='product-price'>Harga (IDR)</Label>
                  <Input
                    id='product-price'
                    type='number'
                    min={0}
                    step={1000}
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(Number(event.target.value))}
                    aria-invalid={Boolean(serverErrors.price)}
                  />
                  {serverErrors.price && (
                    <p className='text-destructive text-xs'>{serverErrors.price}</p>
                  )}
                </div>
              )}
            </form.Field>
          </div>

          <form.Field name='photo_url'>
            {(field) => (
              <div className='space-y-1.5'>
                <Label htmlFor='product-photo'>URL foto (opsional)</Label>
                <Input
                  id='product-photo'
                  type='url'
                  placeholder='https://cdn.example.com/produk.png'
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={(event) => field.handleChange(event.target.value)}
                  aria-invalid={Boolean(serverErrors.photo_url)}
                />
                {serverErrors.photo_url && (
                  <p className='text-destructive text-xs'>{serverErrors.photo_url}</p>
                )}
              </div>
            )}
          </form.Field>

          <form.Field name='description'>
            {(field) => (
              <div className='space-y-1.5'>
                <Label htmlFor='product-description'>Deskripsi</Label>
                <Textarea
                  id='product-description'
                  rows={4}
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={(event) => field.handleChange(event.target.value)}
                  aria-invalid={Boolean(serverErrors.description)}
                />
                {serverErrors.description && (
                  <p className='text-destructive text-xs'>{serverErrors.description}</p>
                )}
              </div>
            )}
          </form.Field>

          {error && (
            <p role='alert' className='text-destructive text-sm'>
              {error}
            </p>
          )}

          <div className='flex flex-wrap justify-end gap-2'>
            <Button variant='outline' nativeButton={false} render={<Link to='/dashboard/product' />}>
              Batal
            </Button>
            <form.Subscribe selector={(state) => state.isSubmitting}>
              {(isSubmitting) => (
                <LoadingButton type='submit' loading={isSubmitting}>
                  {submitLabel}
                </LoadingButton>
              )}
            </form.Subscribe>
          </div>
        </form>
      </CardContent>
    </Card>
  );
}
