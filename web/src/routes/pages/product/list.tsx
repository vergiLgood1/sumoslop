import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useSearchParams } from 'react-router';
import { useEffect, useState } from 'react';
import { toast } from 'sonner';

import { Icons } from '@/components/icons';
import PageContainer from '@/components/layout/page-container';
import { Button } from '@/components/ui/button';
import { useAuth } from '@/features/auth/context';
import { productMutations, productQueries } from '@/features/products/api/queries';
import { ProductTable } from '@/features/products/components/product-table';
import { ApiError } from '@/lib/api-error';

const PAGE_SIZE = 10;

export function ProductPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin';
  const queryClient = useQueryClient();

  // Filters live in the URL so a filtered list survives reload and can be shared.
  const [searchParams, setSearchParams] = useSearchParams();
  const page = Math.max(1, Number(searchParams.get('page')) || 1);
  const search = searchParams.get('search') ?? '';
  const category = searchParams.get('category') ?? 'all';
  const sort = searchParams.get('sort') ?? '-created_at';

  function setFilters(next: Record<string, string>) {
    const params = new URLSearchParams(searchParams);
    for (const [key, value] of Object.entries(next)) {
      if (value) params.set(key, value);
      else params.delete(key);
    }
    setSearchParams(params, { replace: true });
  }

  const [searchInput, setSearchInput] = useState(search);

  useEffect(() => {
    const timer = setTimeout(() => {
      if (searchInput !== search) setFilters({ search: searchInput, page: '1' });
    }, 300);
    return () => clearTimeout(timer);
    // setFilters is derived from searchParams; re-running on every param change would loop.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [searchInput, search]);

  const list = useQuery(
    productQueries.list({
      page,
      limit: PAGE_SIZE,
      search: search || undefined,
      categories: category === 'all' ? undefined : [category],
      sort
    })
  );

  const remove = useMutation({
    ...productMutations.remove(),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['products'] });
      toast.success('Produk dihapus');
    },
    onError: (error) => {
      toast.error(error instanceof ApiError ? error.message : 'Gagal menghapus produk');
    }
  });

  return (
    <PageContainer
      pageTitle='Produk'
      pageDescription='Katalog layanan dan barang yang dijual di Sumoslop.'
      pageHeaderAction={
        isAdmin ? (
          <Button nativeButton={false} render={<Link to='/dashboard/product/new' />}>
            <Icons.add /> Produk baru
          </Button>
        ) : null
      }
    >
      <ProductTable
        products={list.data?.products ?? []}
        total={list.data?.total_products ?? 0}
        page={page}
        limit={PAGE_SIZE}
        search={searchInput}
        category={category}
        sort={sort}
        isLoading={list.isLoading}
        isError={list.isError}
        isAdmin={isAdmin}
        onSearchChange={setSearchInput}
        onCategoryChange={(value) => setFilters({ category: value, page: '1' })}
        onSortChange={(value) => setFilters({ sort: value, page: '1' })}
        onPageChange={(value) => setFilters({ page: String(value) })}
        onDelete={(id) => remove.mutate(id)}
        isDeleting={remove.isPending}
      />
    </PageContainer>
  );
}
