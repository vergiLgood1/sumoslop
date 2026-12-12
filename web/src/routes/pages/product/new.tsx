import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useNavigate } from 'react-router';
import { toast } from 'sonner';

import PageContainer from '@/components/layout/page-container';
import { productMutations } from '@/features/products/api/queries';
import { ProductForm } from '@/features/products/components/product-form';
import type { ProductInput } from '@/features/products/api/types';
import { ApiError } from '@/lib/api-error';

export function ProductNewPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [serverError, setServerError] = useState<ApiError | null>(null);

  const create = useMutation({
    ...productMutations.create(),
    onSuccess: (product) => {
      void queryClient.invalidateQueries({ queryKey: ['products'] });
      toast.success('Produk dibuat');
      navigate(`/dashboard/product/${product.id}`, { replace: true });
    }
  });

  async function handleSubmit(input: ProductInput) {
    setServerError(null);
    try {
      await create.mutateAsync(input);
    } catch (error) {
      const apiError = error instanceof ApiError ? error : null;
      setServerError(apiError);
      if (!apiError?.fields) {
        toast.error(apiError?.message ?? 'Gagal menyimpan produk');
      }
    }
  }

  return (
    <PageContainer
      pageTitle='Produk baru'
      pageDescription='Tambahkan layanan atau barang ke katalog.'
    >
      <div className='max-w-2xl'>
        <ProductForm
          submitLabel='Simpan produk'
          onSubmit={handleSubmit}
          error={serverError && !serverError.fields ? serverError.message : null}
          fieldErrors={serverError?.fields}
        />
      </div>
    </PageContainer>
  );
}
