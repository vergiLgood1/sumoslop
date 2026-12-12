import { apiClient } from '@/lib/api-client';

import type { Product, ProductFilters, ProductInput, ProductsResponse } from './types';

const DEFAULT_LIMIT = 10;

export const productsService = {
  async getProducts(filters: ProductFilters = {}): Promise<ProductsResponse> {
    const page = filters.page && filters.page > 0 ? filters.page : 1;
    const limit = filters.limit && filters.limit > 0 ? filters.limit : DEFAULT_LIMIT;

    const envelope = await apiClient.get<Product[]>('/products', {
      page,
      limit,
      search: filters.search,
      categories: filters.categories,
      sort: filters.sort
    });

    return {
      total_products: envelope.total ?? envelope.data.length,
      offset: (page - 1) * limit,
      limit,
      products: envelope.data
    };
  },

  async getProduct(id: number): Promise<Product> {
    const envelope = await apiClient.get<Product>(`/products/${id}`);
    return envelope.data;
  },

  async createProduct(input: ProductInput): Promise<Product> {
    const envelope = await apiClient.post<Product>('/products', input);
    return envelope.data;
  },

  async updateProduct(id: number, input: ProductInput): Promise<Product> {
    const envelope = await apiClient.patch<Product>(`/products/${id}`, input);
    return envelope.data;
  },

  async deleteProduct(id: number): Promise<void> {
    await apiClient.delete(`/products/${id}`);
  }
};
