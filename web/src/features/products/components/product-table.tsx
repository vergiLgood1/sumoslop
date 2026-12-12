import { Link } from 'react-router';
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
import { formatIDR, formatShortDate } from '@/lib/format';

import { categoryOptions, sortOptions } from '../constants/product-options';
import type { Product } from '../api/types';

export type ProductTableProps = {
  products: Product[];
  total: number;
  page: number;
  limit: number;
  search: string;
  category: string;
  sort: string;
  isLoading?: boolean;
  isError?: boolean;
  isAdmin: boolean;
  onSearchChange: (value: string) => void;
  onCategoryChange: (value: string) => void;
  onSortChange: (value: string) => void;
  onPageChange: (page: number) => void;
  onDelete: (id: number) => void;
  isDeleting?: boolean;
};

export function ProductTable({
  products,
  total,
  page,
  limit,
  search,
  category,
  sort,
  isLoading,
  isError,
  isAdmin,
  onSearchChange,
  onCategoryChange,
  onSortChange,
  onPageChange,
  onDelete,
  isDeleting
}: ProductTableProps) {
  const [pendingDelete, setPendingDelete] = useState<Product | null>(null);
  const totalPages = Math.max(1, Math.ceil(total / limit));

  return (
    <div className='space-y-4'>
      <div className='flex flex-wrap items-center gap-2'>
        <div className='relative min-w-48 flex-1'>
          <Icons.search className='text-muted-foreground pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2' />
          <Input
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder='Cari nama atau deskripsi…'
            className='pl-8'
            aria-label='Cari produk'
          />
        </div>
        <Select value={category} onValueChange={(value) => onCategoryChange(String(value))}>
          <SelectTrigger className='w-40' aria-label='Filter kategori'>
            <SelectValue>
              {(value) =>
                categoryOptions.find((option) => option.value === value)?.label ?? 'Semua kategori'
              }
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value='all'>Semua kategori</SelectItem>
            {categoryOptions.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select value={sort} onValueChange={(value) => onSortChange(String(value))}>
          <SelectTrigger className='w-44' aria-label='Urutkan'>
            <SelectValue>
              {(value) => sortOptions.find((option) => option.value === value)?.label ?? 'Terbaru'}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {sortOptions.map((option) => (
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
              <TableHead className='w-14'>Foto</TableHead>
              <TableHead>Nama</TableHead>
              <TableHead className='hidden md:table-cell'>Kategori</TableHead>
              <TableHead className='text-right'>Harga</TableHead>
              <TableHead className='hidden lg:table-cell'>Diperbarui</TableHead>
              {isAdmin && <TableHead className='w-12' aria-label='Aksi' />}
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading &&
              Array.from({ length: Math.min(limit, 5) }).map((_, index) => (
                <TableRow key={`skeleton-${index}`}>
                  <TableCell>
                    <Skeleton className='size-10 rounded-md' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='h-4 w-48' />
                  </TableCell>
                  <TableCell className='hidden md:table-cell'>
                    <Skeleton className='h-4 w-20' />
                  </TableCell>
                  <TableCell>
                    <Skeleton className='ml-auto h-4 w-24' />
                  </TableCell>
                  <TableCell className='hidden lg:table-cell'>
                    <Skeleton className='h-4 w-24' />
                  </TableCell>
                  {isAdmin && <TableCell />}
                </TableRow>
              ))}

            {!isLoading && isError && (
              <TableRow>
                <TableCell colSpan={isAdmin ? 6 : 5} className='text-destructive py-10 text-center'>
                  Gagal memuat produk. Coba muat ulang halaman.
                </TableCell>
              </TableRow>
            )}

            {!isLoading && !isError && products.length === 0 && (
              <TableRow>
                <TableCell colSpan={isAdmin ? 6 : 5} className='text-muted-foreground py-10 text-center'>
                  Tidak ada produk yang cocok.
                </TableCell>
              </TableRow>
            )}

            {!isLoading &&
              !isError &&
              products.map((product) => (
                <TableRow key={product.id}>
                  <TableCell>
                    {product.photo_url ? (
                      <img
                        src={product.photo_url}
                        alt=''
                        loading='lazy'
                        className='bg-muted size-10 rounded-md object-cover'
                      />
                    ) : (
                      <div className='bg-muted flex size-10 items-center justify-center rounded-md'>
                        <Icons.product className='text-muted-foreground size-4' />
                      </div>
                    )}
                  </TableCell>
                  <TableCell className='max-w-72'>
                    <p className='truncate font-medium'>{product.name}</p>
                    <p className='text-muted-foreground truncate text-xs'>
                      {product.description || '—'}
                    </p>
                  </TableCell>
                  <TableCell className='hidden md:table-cell'>
                    <Badge variant='secondary'>{product.category}</Badge>
                  </TableCell>
                  <TableCell className='text-right tabular-nums'>{formatIDR(product.price)}</TableCell>
                  <TableCell className='text-muted-foreground hidden lg:table-cell'>
                    {formatShortDate(product.updated_at)}
                  </TableCell>
                  {isAdmin && (
                    <TableCell>
                      <DropdownMenu>
                        <DropdownMenuTrigger
                          render={<Button variant='ghost' size='icon' aria-label='Aksi produk' />}
                        >
                          <Icons.ellipsis />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align='end' className='w-40'>
                          <DropdownMenuItem
                            nativeButton={false}
                            render={<Link to={`/dashboard/product/${product.id}`} />}
                          >
                            <Icons.edit /> Ubah
                          </DropdownMenuItem>
                          <DropdownMenuItem
                            variant='destructive'
                            onClick={() => setPendingDelete(product)}
                          >
                            <Icons.trash /> Hapus
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </TableCell>
                  )}
                </TableRow>
              ))}
          </TableBody>
        </Table>
      </div>

      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='text-muted-foreground text-sm'>
          Menampilkan {products.length} dari {total} produk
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

      <AlertDialog open={Boolean(pendingDelete)} onOpenChange={(open) => !open && setPendingDelete(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Hapus produk?</AlertDialogTitle>
            <AlertDialogDescription>
              {pendingDelete ? `"${pendingDelete.name}" akan dihapus permanen.` : ''}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              disabled={isDeleting}
              onClick={() => {
                if (pendingDelete) onDelete(pendingDelete.id);
                setPendingDelete(null);
              }}
            >
              Hapus
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
