package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/auth"
	"sumoslop/api/internal/dashboard"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/product"
	"sumoslop/api/internal/user"
)

type fakeAuthAdmin struct{}

func (fakeAuthAdmin) SessionByToken(ctx context.Context, raw string) (*auth.Session, error) {
	admin := fixedUser
	admin.Role = user.RoleAdmin
	return &auth.Session{RawToken: raw, User: admin, ExpiresAt: time.Now().Add(time.Hour)}, nil
}

type fakeProduct struct {
	page   product.Page
	items  []product.Product
	lastLP product.ListParams
	lastIn product.Input
}

func (f *fakeProduct) List(ctx context.Context, p product.ListParams) (product.Page, error) {
	f.lastLP = p
	return f.page, nil
}

func (f *fakeProduct) Get(ctx context.Context, id int64) (product.Product, error) {
	return f.items[0], nil
}

func (f *fakeProduct) Create(ctx context.Context, in product.Input) (product.Product, error) {
	f.lastIn = in
	return f.items[0], nil
}

func (f *fakeProduct) Update(ctx context.Context, id int64, in product.Input) (product.Product, error) {
	f.lastIn = in
	return f.items[0], nil
}

func (f *fakeProduct) Delete(ctx context.Context, id int64) error { return nil }

func newProductServer(t *testing.T) (*fakeProduct, http.Handler, http.Handler, http.Handler) {
	t.Helper()
	fake := &fakeProduct{
		items: []product.Product{{
			ID: 1, PhotoURL: "http://x/y.png", Name: "Lampu", Description: "meja",
			Category: "rumah", Price: 150000, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}},
	}
	fake.page = product.Page{Items: fake.items, Total: 1}
	h := handlers.NewProduct(fake)

	authed := http.NewServeMux()
	auth := middleware.RequireAuth(fakeAuth{}, "sumoslop_session")
	authed.Handle("GET /api/v1/products", auth(http.HandlerFunc(h.List)))
	authed.Handle("GET /api/v1/products/{id}", auth(http.HandlerFunc(h.Get)))

	admin := http.NewServeMux()
	adminOnly := middleware.RequireAdmin(fakeAuthAdmin{}, "sumoslop_session")
	admin.Handle("POST /api/v1/products", adminOnly(http.HandlerFunc(h.Create)))
	admin.Handle("PATCH /api/v1/products/{id}", adminOnly(http.HandlerFunc(h.Update)))
	admin.Handle("DELETE /api/v1/products/{id}", adminOnly(http.HandlerFunc(h.Delete)))

	// Same admin routes but behind a non-admin session, to prove the gate.
	userSrv := http.NewServeMux()
	userOnly := middleware.RequireAdmin(fakeAuth{}, "sumoslop_session")
	userSrv.Handle("POST /api/v1/products", userOnly(http.HandlerFunc(h.Create)))
	return fake, authed, admin, userSrv
}

func TestProductListEnvelopeAndFilters(t *testing.T) {
	fake, srv, _, _ := newProductServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/products?page=2&limit=5&search=lampu&sort=-price&categories=rumah,dekorasi", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"total":1`) || !strings.Contains(body, `"photo_url":"http://x/y.png"`) {
		t.Fatalf("body=%s", body)
	}
	if fake.lastLP.Page != 2 || fake.lastLP.Limit != 5 || fake.lastLP.Sort != "-price" || fake.lastLP.Search != "lampu" {
		t.Fatalf("params=%+v", fake.lastLP)
	}
	if len(fake.lastLP.Categories) != 2 {
		t.Fatalf("categories=%+v", fake.lastLP.Categories)
	}
}

func TestProductCreateRequiresAdmin(t *testing.T) {
	fake, _, adminSrv, userSrv := newProductServer(t)
	payload := `{"photo_url":"http://x/y.png","name":"Lampu","description":"meja","category":"rumah","price":150000}`

	rec := httptest.NewRecorder()
	userSrv.ServeHTTP(rec, authedRequest("POST", "/api/v1/products", payload))
	if rec.Code != 403 {
		t.Fatalf("non-admin code=%d", rec.Code)
	}
	if fake.lastIn.Name != "" {
		t.Fatal("non-admin reached the service")
	}

	rec = httptest.NewRecorder()
	adminSrv.ServeHTTP(rec, authedRequest("POST", "/api/v1/products", payload))
	if rec.Code != 201 {
		t.Fatalf("admin code=%d body=%s", rec.Code, rec.Body)
	}
	if fake.lastIn.Name != "Lampu" || fake.lastIn.Price != 150000 {
		t.Fatalf("input=%+v", fake.lastIn)
	}
}

func TestProductDeleteReturns204(t *testing.T) {
	_, _, srv, _ := newProductServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/products/1", ""))
	if rec.Code != 204 {
		t.Fatalf("code=%d", rec.Code)
	}
}

type fakeDashboard struct{ summary dashboard.Summary }

func (f *fakeDashboard) Summary(ctx context.Context, id uuid.UUID) (dashboard.Summary, error) {
	return f.summary, nil
}

func TestDashboardSummaryShape(t *testing.T) {
	h := handlers.NewDashboard(&fakeDashboard{summary: dashboard.Summary{
		Balance: 25000, TopupsThisMonth: 10000, TransactionsThisMonth: 2, Products: 3,
	}})
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/dashboard/summary",
		middleware.RequireAuth(fakeAuth{}, "sumoslop_session")(http.HandlerFunc(h.Summary)))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, authedRequest("GET", "/api/v1/dashboard/summary", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	for _, want := range []string{`"balance":25000`, `"transactions_this_month":2`, `"products":3`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("missing %s in %s", want, rec.Body)
		}
	}
}
