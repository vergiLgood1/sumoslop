package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/product"
)

// ProductService is the catalogue surface the handlers need.
type ProductService interface {
	List(ctx context.Context, p product.ListParams) (product.Page, error)
	Get(ctx context.Context, id int64) (product.Product, error)
	Create(ctx context.Context, in product.Input) (product.Product, error)
	Update(ctx context.Context, id int64, in product.Input) (product.Product, error)
	Delete(ctx context.Context, id int64) error
}

// Product bundles the catalogue handlers.
type Product struct {
	svc ProductService
}

// NewProduct builds the product handler set.
func NewProduct(svc ProductService) *Product { return &Product{svc: svc} }

func productJSON(p product.Product) map[string]any {
	return map[string]any{
		"id":          p.ID,
		"photo_url":   p.PhotoURL,
		"name":        p.Name,
		"description": p.Description,
		"category":    p.Category,
		"price":       p.Price,
		"created_at":  p.CreatedAt,
		"updated_at":  p.UpdatedAt,
	}
}

// List returns a filtered page of products.
func (h *Product) List(w http.ResponseWriter, r *http.Request) {
	page, limit, err := httpx.Pagination(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	q := r.URL.Query()
	res, err := h.svc.List(r.Context(), product.ListParams{
		Page: page, Limit: limit,
		Categories: splitCSV(q.Get("categories")),
		Search:     q.Get("search"),
		Sort:       q.Get("sort"),
	})
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(res.Items))
	for _, p := range res.Items {
		items = append(items, productJSON(p))
	}
	httpx.List(w, items, res.Total)
}

// Get returns one product.
func (h *Product) Get(w http.ResponseWriter, r *http.Request) {
	id, err := productID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, err := h.svc.Get(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, productJSON(p))
}

// Create inserts a product.
func (h *Product) Create(w http.ResponseWriter, r *http.Request) {
	in, err := decodeProductInput(w, r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, err := h.svc.Create(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.Created(w, productJSON(p))
}

// Update replaces a product.
func (h *Product) Update(w http.ResponseWriter, r *http.Request) {
	id, err := productID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	in, err := decodeProductInput(w, r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, err := h.svc.Update(r.Context(), id, in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.OK(w, productJSON(p))
}

// Delete removes a product.
func (h *Product) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := productID(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func productID(r *http.Request) (int64, error) {
	raw := chi.URLParam(r, "id")
	if raw == "" {
		raw = r.PathValue("id")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id < 1 {
		return 0, httpx.NotFound()
	}
	return id, nil
}

func decodeProductInput(w http.ResponseWriter, r *http.Request) (product.Input, error) {
	var body struct {
		PhotoURL    string `json:"photo_url"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Category    string `json:"category"`
		Price       int64  `json:"price"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		return product.Input{}, httpx.BadRequest("body tidak valid")
	}
	return product.Input{
		PhotoURL: body.PhotoURL, Name: body.Name, Description: body.Description,
		Category: body.Category, Price: body.Price,
	}, nil
}

func splitCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
