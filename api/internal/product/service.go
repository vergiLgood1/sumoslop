package product

import (
	"context"
	"errors"
	"net/url"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/store"
)

const maxLimit = 100

// Service owns catalogue reads and admin writes.
type Service struct {
	pool *store.Pool
}

// NewService builds the product service.
func NewService(pool *store.Pool) *Service { return &Service{pool: pool} }

// List returns a filtered page of products.
func (s *Service) List(ctx context.Context, p ListParams) (Page, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 10
	}
	if p.Limit > maxLimit {
		p.Limit = maxLimit
	}

	rows, total, err := store.ListProducts(ctx, s.pool, store.ListProductsParams{
		Page: p.Page, Limit: p.Limit, Categories: p.Categories, Search: p.Search, Sort: p.Sort,
	})
	if err != nil {
		return Page{}, err
	}

	items := make([]Product, 0, len(rows))
	for _, r := range rows {
		items = append(items, toProduct(r))
	}
	return Page{Items: items, Total: total}, nil
}

// Get returns one product.
func (s *Service) Get(ctx context.Context, id int64) (Product, error) {
	row, err := store.GetProduct(ctx, s.pool, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Product{}, httpx.NotFound()
		}
		return Product{}, err
	}
	return toProduct(row), nil
}

// Input carries writable product fields.
type Input struct {
	PhotoURL    string
	Name        string
	Description string
	Category    string
	Price       int64
}

func validate(in Input) error {
	fields := map[string]string{}
	if in.Name == "" {
		fields["name"] = "nama wajib diisi"
	}
	if in.Category == "" {
		fields["category"] = "kategori wajib diisi"
	}
	if in.Price < 0 {
		fields["price"] = "harga tidak boleh negatif"
	}
	if in.PhotoURL != "" {
		u, err := url.Parse(in.PhotoURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			fields["photo_url"] = "harus URL http atau https"
		}
	}
	if len(fields) > 0 {
		return httpx.Validation(fields)
	}
	return nil
}

// Create inserts a product.
func (s *Service) Create(ctx context.Context, in Input) (Product, error) {
	if err := validate(in); err != nil {
		return Product{}, err
	}
	row, err := store.InsertProduct(ctx, s.pool, store.ProductRow{
		PhotoURL: in.PhotoURL, Name: in.Name, Description: in.Description,
		Category: in.Category, Price: in.Price,
	})
	if err != nil {
		return Product{}, err
	}
	return toProduct(row), nil
}

// Update replaces the writable fields of a product.
func (s *Service) Update(ctx context.Context, id int64, in Input) (Product, error) {
	if err := validate(in); err != nil {
		return Product{}, err
	}
	row, err := store.UpdateProduct(ctx, s.pool, id, store.ProductRow{
		PhotoURL: in.PhotoURL, Name: in.Name, Description: in.Description,
		Category: in.Category, Price: in.Price,
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Product{}, httpx.NotFound()
		}
		return Product{}, err
	}
	return toProduct(row), nil
}

// Delete removes a product.
func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := store.DeleteProduct(ctx, s.pool, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return httpx.NotFound()
		}
		return err
	}
	return nil
}

func toProduct(r store.ProductRow) Product {
	return Product{
		ID: r.ID, PhotoURL: r.PhotoURL, Name: r.Name, Description: r.Description,
		Category: r.Category, Price: r.Price, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}
