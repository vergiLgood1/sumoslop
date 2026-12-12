import { describe, expect, it, vi, afterEach } from 'vitest';

import { productsService } from './service';

const product = (id: number) => ({
  id,
  photo_url: 'https://cdn.example.com/p.png',
  name: `Produk ${id}`,
  description: 'deskripsi',
  category: 'rumah',
  price: 150000,
  created_at: '2026-12-12T00:00:00Z',
  updated_at: '2026-12-12T00:00:00Z'
});

function mockFetch(payload: unknown, status = 200) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => payload
  });
  vi.stubGlobal('fetch', fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('productsService', () => {
  it('maps the backend list envelope to the template shape', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', total: 2, data: [product(1), product(2)] });

    const res = await productsService.getProducts({ page: 2, limit: 10, search: 'lampu' });

    expect(res.total_products).toBe(2);
    expect(res.offset).toBe(10);
    expect(res.limit).toBe(10);
    expect(res.products).toHaveLength(2);
    expect(res.products[0].photo_url).toBeDefined();

    const [url] = fetchMock.mock.calls[0];
    expect(url).toContain('page=2');
    expect(url).toContain('search=lampu');
  });

  it('sends categories as a CSV', async () => {
    const fetchMock = mockFetch({ success: true, time: 't', total: 0, data: [] });

    await productsService.getProducts({ categories: ['rumah', 'kantor'] });

    const [url] = fetchMock.mock.calls[0];
    expect(url).toContain('categories=rumah%2Ckantor');
  });

  it('surfaces ApiError fields on create', async () => {
    mockFetch(
      { success: false, time: 't', message: 'validasi', errors: { name: 'wajib diisi' } },
      422
    );

    await expect(
      productsService.createProduct({ name: '', category: 'rumah', price: 1, description: '' })
    ).rejects.toMatchObject({ status: 422, fields: { name: 'wajib diisi' } });
  });

  it('maps a single product', async () => {
    mockFetch({ success: true, time: 't', data: product(7) });

    const res = await productsService.getProduct(7);

    expect(res.id).toBe(7);
    expect(res.name).toBe('Produk 7');
  });

  it('returns nothing on delete', async () => {
    mockFetch({ success: true, time: 't', data: { deleted: true } });

    await expect(productsService.deleteProduct(7)).resolves.toBeUndefined();
  });
});
