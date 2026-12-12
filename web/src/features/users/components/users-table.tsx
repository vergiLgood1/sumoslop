import { useState } from 'react';

import { Icons } from '@/components/icons';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle
} from '@/components/ui/alert-dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow
} from '@/components/ui/table';
import { formatShortDate } from '@/lib/format';

import type { User, UserPatch } from '../api/types';
import { userRoleOptions } from '../schemas/user-filters';

export const userSortOptions = [
  { value: '-created_at', label: 'Terbaru' },
  { value: 'created_at', label: 'Terlama' },
  { value: 'name', label: 'Nama A–Z' },
  { value: '-name', label: 'Nama Z–A' }
];

type PendingChange = { user: User; patch: UserPatch };

export type UsersTableProps = {
  users: User[];
  total: number;
  page: number;
  limit: number;
  search: string;
  role: string;
  sort: string;
  isLoading?: boolean;
  isError?: boolean;
  currentUserId?: string;
  onSearchChange: (value: string) => void;
  onRoleChange: (value: string) => void;
  onSortChange: (value: string) => void;
  onPageChange: (page: number) => void;
  onPatch: (id: string, patch: UserPatch) => void;
  pendingId?: string | null;
};

function patchLabel(patch: UserPatch, user: User): string {
  if (patch.status === 'suspended') return `Tangguhkan akun ${user.first_name}?`;
  if (patch.status === 'active') return `Aktifkan kembali akun ${user.first_name}?`;
  if (patch.role === 'admin') return `Jadikan ${user.first_name} admin?`;
  return `Turunkan ${user.first_name} menjadi pengguna?`;
}

function patchDescription(patch: UserPatch): string {
  if (patch.status === 'suspended')
    return 'Sesi aktifnya dihentikan dan ia tidak bisa masuk sampai diaktifkan lagi.';
  if (patch.status === 'active') return 'Akun ini bisa masuk dan memakai layanan seperti biasa.';
  if (patch.role === 'admin') return 'Admin dapat mengelola produk dan akun pengguna lain.';
  return 'Akses pengelolaan produk dan pengguna dicabut.';
}

export function UsersTable({
  users,
  total,
  page,
  limit,
  search,
  role,
  sort,
  isLoading,
  isError,
  currentUserId,
  onSearchChange,
  onRoleChange,
  onSortChange,
  onPageChange,
  onPatch,
  pendingId
}: UsersTableProps) {
  const [pending, setPending] = useState<PendingChange | null>(null);
  const totalPages = Math.max(1, Math.ceil(total / limit));

  return (
    <div className='space-y-4'>
      <div className='flex flex-wrap items-center gap-2'>
        <div className='relative min-w-48 flex-1'>
          <Icons.search className='text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2' />
          <Input
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder='Cari nama atau email…'
            className='pl-8'
            aria-label='Cari pengguna'
          />
        </div>
        <Select value={role} onValueChange={(value) => onRoleChange(String(value))}>
          <SelectTrigger className='w-40' aria-label='Filter peran'>
            <SelectValue>
              {(value) => userRoleOptions.find((option) => option.value === value)?.label ?? 'Semua peran'}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>Semua peran</SelectItem>
            {userRoleOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={sort} onValueChange={(value) => onSortChange(String(value))}>
          <SelectTrigger className='w-40' aria-label='Urutkan'>
            <SelectValue>
              {(value) => userSortOptions.find((option) => option.value === value)?.label ?? 'Terbaru'}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {userSortOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className='overflow-hidden rounded-lg border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Pengguna</TableHead>
              <TableHead className='hidden md:table-cell'>Peran</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className='hidden lg:table-cell'>Terdaftar</TableHead>
              <TableHead className='w-12' aria-label='Aksi' />
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading &&
              Array.from({ length: Math.min(limit, 5) }).map((_, index) => (
                <TableRow key={`skeleton-${index}`}>
                  <TableCell>
                    <Skeleton className='h-4 w-48' />
                  </TableCell>
                  <TableCell className='hidden md:table-cell'>
                    <Skeleton className='h-4 w-16' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-20' />
                  </TableCell>
                  <TableCell className='hidden lg:table-cell'>
                    <Skeleton className='h-4 w-24' />
                  </TableCell>
                  <TableCell />
                </TableRow>
              ))}

            {!isLoading && isError && (
              <TableRow>
                <TableCell colSpan={5} className='text-destructive py-10 text-center'>
                  Gagal memuat pengguna. Coba muat ulang halaman.
                </TableCell>
              </TableRow>
            )}

            {!isLoading && !isError && users.length === 0 && (
              <TableRow>
                <TableCell colSpan={5} className='text-muted-foreground py-10 text-center'>
                  Tidak ada pengguna yang cocok.
                </TableCell>
              </TableRow>
            )}

            {!isLoading &&
              !isError &&
              users.map((user) => (
                <TableRow key={user.id}>
                  <TableCell className='max-w-72'>
                    <p className='truncate font-medium'>
                      {user.first_name} {user.last_name}
                    </p>
                    <p className='text-muted-foreground truncate text-xs'>{user.email}</p>
                  </TableCell>
                  <TableCell className='hidden md:table-cell'>
                    <Badge variant={user.role === 'admin' ? 'default' : 'secondary'}>
                      {user.role === 'admin' ? 'Admin' : 'Pengguna'}
                    </Badge>
                  </TableCell>
                  <TableCell>
                    <Badge variant={user.status === 'active' ? 'outline' : 'destructive'}>
                      {user.status === 'active' ? 'Aktif' : 'Ditangguhkan'}
                    </Badge>
                  </TableCell>
                  <TableCell className='text-muted-foreground hidden lg:table-cell'>
                    {formatShortDate(user.created_at)}
                  </TableCell>
                  <TableCell>
                    <DropdownMenu>
                      <DropdownMenuTrigger
                        render={<Button variant='ghost' size='icon' aria-label={`Aksi untuk ${user.email}`} />}
                      >
                        <Icons.ellipsis />
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align='end' className='w-52'>
                        <DropdownMenuItem
                          disabled={pendingId === user.id}
                          onClick={() =>
                            setPending({
                              user,
                              patch: { role: user.role === 'admin' ? 'user' : 'admin' }
                            })
                          }
                        >
                          <Icons.userPen />{' '}
                          {user.role === 'admin' ? 'Turunkan ke pengguna' : 'Jadikan admin'}
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          variant={user.status === 'active' ? 'destructive' : 'default'}
                          disabled={pendingId === user.id || user.id === currentUserId}
                          onClick={() =>
                            setPending({
                              user,
                              patch: { status: user.status === 'active' ? 'suspended' : 'active' }
                            })
                          }
                        >
                          {user.status === 'active' ? <Icons.trash /> : <Icons.check />}{' '}
                          {user.status === 'active' ? 'Tangguhkan' : 'Aktifkan'}
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              ))}
          </TableBody>
        </Table>
      </div>

      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='text-muted-foreground text-sm'>
          Menampilkan {users.length} dari {total} pengguna
        </p>
        <div className='flex items-center gap-2'>
          <Button
            variant='outline'
            size='sm'
            disabled={page <= 1 || isLoading}
            onClick={() => onPageChange(page - 1)}
          >
            Sebelumnya
          </Button>
          <span className='text-muted-foreground text-sm tabular-nums'>
            {page} / {totalPages}
          </span>
          <Button
            variant='outline'
            size='sm'
            disabled={page >= totalPages || isLoading}
            onClick={() => onPageChange(page + 1)}
          >
            Berikutnya
          </Button>
        </div>
      </div>

      <AlertDialog open={Boolean(pending)} onOpenChange={(open) => !open && setPending(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{pending ? patchLabel(pending.patch, pending.user) : ''}</AlertDialogTitle>
            <AlertDialogDescription>
              {pending ? patchDescription(pending.patch) : ''}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              disabled={Boolean(pendingId)}
              onClick={() => {
                if (pending) onPatch(pending.user.id, pending.patch);
                setPending(null);
              }}
            >
              Lanjutkan
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
