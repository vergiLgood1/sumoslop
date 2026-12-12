import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router';
import { toast } from 'sonner';

import PageContainer from '@/components/layout/page-container';
import { useAuth } from '@/features/auth/context';
import { userMutations, userQueries } from '@/features/users/api/queries';
import { UsersTable } from '@/features/users/components/users-table';
import { parseUserFilters } from '@/features/users/schemas/user-filters';
import { ApiError } from '@/lib/api-error';

const PAGE_SIZE = 10;

export function UsersPage() {
  const { user } = useAuth();
  const isAdmin = user?.role === 'admin';
  const queryClient = useQueryClient();

  // Filters live in the URL so a filtered list survives reload and can be shared.
  const [searchParams, setSearchParams] = useSearchParams();
  const filters = parseUserFilters(searchParams);
  const page = filters.page ?? 1;
  const sort = filters.sort ?? '-created_at';
  const search = filters.search ?? '';
  const role = filters.roles?.[0] ?? 'all';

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
    userQueries.list({
      page,
      limit: PAGE_SIZE,
      search: search || undefined,
      roles: filters.roles,
      sort
    })
  );

  const update = useMutation({
    ...userMutations.update(),
    onSuccess: (updated) => {
      void queryClient.invalidateQueries({ queryKey: ['users'] });
      toast.success(`Akun ${updated.email} diperbarui`);
    },
    onError: (error) => {
      // 409 carries the server's reason ("tidak bisa menangguhkan akun sendiri").
      toast.error(error instanceof ApiError ? error.message : 'Gagal memperbarui pengguna');
    }
  });

  const pendingId = update.isPending ? (update.variables?.id ?? null) : null;

  if (!isAdmin) {
    return (
      <PageContainer
        pageTitle='Pengguna'
        pageDescription='Kelola akun dan peran pengguna Sumoslop.'
      >
        <p className='text-muted-foreground py-10 text-center text-sm'>
          Halaman ini hanya untuk admin.
        </p>
      </PageContainer>
    );
  }

  return (
    <PageContainer
      pageTitle='Pengguna'
      pageDescription='Kelola akun, peran, dan status pengguna Sumoslop.'
    >
      <UsersTable
        users={list.data?.users ?? []}
        total={list.data?.total_users ?? 0}
        page={page}
        limit={PAGE_SIZE}
        search={searchInput}
        role={role}
        sort={sort}
        isLoading={list.isLoading}
        isError={list.isError}
        currentUserId={user?.id}
        onSearchChange={setSearchInput}
        onRoleChange={(value) => setFilters({ roles: value === 'all' ? '' : value, page: '1' })}
        onSortChange={(value) => setFilters({ sort: value, page: '1' })}
        onPageChange={(value) => setFilters({ page: String(value) })}
        onPatch={(id, patch) => update.mutate({ id, patch })}
        pendingId={pendingId}
      />
    </PageContainer>
  );
}
