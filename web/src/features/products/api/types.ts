/** Wire + domain shape of a product. Ids are bigserial, so they arrive as JSON numbers. */
export type Product = {
  id: number;
  photo_url: string;
  name: string;
  description: string;
  category: string;
  price: number;
  created_at: string;
  updated_at: string;
};

export type ProductInput = {
  name: string;
  category: string;
  price: number;
  description: string;
  photo_url?: string;
};

export type ProductFilters = {
  page?: number;
  limit?: number;
  categories?: string[] | string;
  search?: string;
  sort?: string;
};

export type ProductsResponse = {
  total_products: number;
  offset: number;
  limit: number;
  products: Product[];
};
