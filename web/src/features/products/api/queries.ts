import { mutationOptions, queryOptions } from '@tanstack/react-query';

import {
  productsService
} from './service';
import type { ProductFilters, ProductInput } from './types';

export const productQueries = {
  all: () => ['products'] as const,
  list: (filters: ProductFilters) =>
    queryOptions({
      queryKey: [...productQueries.all(), 'list', filters] as const,
      queryFn: () => productsService.getProducts(filters)
    }),
  detail: (id: number) =>
    queryOptions({
      queryKey: [...productQueries.all(), 'detail', id] as const,
      queryFn: () => productsService.getProduct(id)
    })
};

export const productMutations = {
  create: () =>
    mutationOptions({
      mutationFn: (input: ProductInput) => productsService.createProduct(input)
    }),
  update: () =>
    mutationOptions({
      mutationFn: ({ id, input }: { id: number; input: ProductInput }) =>
        productsService.updateProduct(id, input)
    }),
  remove: () =>
    mutationOptions({
      mutationFn: (id: number) => productsService.deleteProduct(id)
    })
};
