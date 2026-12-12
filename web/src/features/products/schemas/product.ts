import { z } from 'zod';

export const productSchema = z.object({
  name: z.string().min(1, 'Nama wajib diisi').max(200),
  category: z.string().min(1, 'Pilih kategori').max(80),
  price: z.number({ message: 'Harga wajib berupa angka' }).int().min(0, 'Harga tidak boleh negatif'),
  description: z.string().max(2000, 'Maksimal 2000 karakter'),
  photo_url: z
    .string()
    .trim()
    .max(2000)
    .refine(
      (value) => value === '' || /^https?:\/\//i.test(value),
      'URL foto harus diawali http:// atau https://'
    )
});

export type ProductFormValues = z.infer<typeof productSchema>;
