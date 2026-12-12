import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router';
import { toast } from 'sonner';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { productMutations, productQueries } from '@/features/products/api/queries';
import { ProductForm } from '@/features/products/components/product-form';
import type { ProductInput } from '@/features/products/api/types';
import { ApiError } from '@/lib/api-error';

export function ProductDetailPage() {
  const params = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [serverError, setServerError] = useState<ApiError | null>(null);

  const productId = Number(params.productId);
  const validId = Number.isInteger(productId) && productId > 0;

  const product = useQuery({
    ...productQueries.detail(productId),
    enabled: validId
  });

  const update = useMutation({
    ...productMutations.update(),
    onSuccess: (updated) => {
      void queryClient.invalidateQueries({ queryKey: ['products'] });
      queryClient.setQueryData(productQueries.detail(productId).queryKey, updated);
      toast.success('Produk diperbarui');
    }
  });

  async function handleSubmit(input: ProductInput) {
    setServerError(null);
    try {
      await update.mutateAsync({ id: productId, input });
    } catch (error) {
      const apiError = error instanceof ApiError ? error : null;
      setServerError(apiError);
      if (!apiError?.fields) {
        toast.error(apiError?.message ?? 'Gagal menyimpan produk');
      }
    }
  }

  if (!validId) {
    return (
      <PageContainer pageTitle='Produk tidak ditemukan'>
        <EmptyBack />
      </PageContainer>
    );
  }

  return (
    <PageContainer
      pageTitle={product.data?.name ?? 'Detail produk'}
      pageDescription='Ubah detail produk, harga, dan kategorinya.'
      pageHeaderAction={
        <Button variant='outline' onClick={() => navigate('/dashboard/product')}>
          <Icons.chevronLeft /> Kembali
        </Button>
      }
    >
      <div className='max-w-2xl'>
        {product.isLoading ? (
          <div className='space-y-3' role='status' aria-label='Memuat produk'>
            <Skeleton className='h-10 w-full' />
            <Skeleton className='h-10 w-full' />
            <Skeleton className='h-32 w-full' />
          </div>
        ) : product.isError ? (
          <EmptyBack message='Produk tidak bisa dimuat. Mungkin sudah dihapus.' />
        ) : (
          <ProductForm
            product={product.data}
            submitLabel='Simpan perubahan'
            onSubmit={handleSubmit}
            error={serverError && !serverError.fields ? serverError.message : null}
            fieldErrors={serverError?.fields}
          />
        )}
      </div>
    </PageContainer>
  );
}

function EmptyBack({ message }: { message?: string }) {
  return (
    <div className='flex flex-col items-start gap-3'>
      <p className='text-muted-foreground text-sm'>
        {message ?? 'Alamat produk tidak valid.'}
      </p>
      <Button variant='outline' nativeButton={false} render={<Link to='/dashboard/product' />}>
        <Icons.chevronLeft /> Kembali ke daftar produk
      </Button>
    </div>
  );
}
