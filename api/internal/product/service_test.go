//go:build integration

package product_test

import (
	"context"
	"testing"

	"sumoslop/api/internal/httpx"
	"sumoslop/api/internal/product"
	"sumoslop/api/internal/store"
	"sumoslop/api/internal/store/storetest"
)

func newProductFixture(t *testing.T) *product.Service {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)
	return product.NewService(pool)
}

func seed(t *testing.T, svc *product.Service, items []product.Input) []product.Product {
	t.Helper()
	out := make([]product.Product, 0, len(items))
	for _, in := range items {
		p, err := svc.Create(context.Background(), in)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func TestProductListSearchAndSort(t *testing.T) {
	svc := newProductFixture(t)
	seed(t, svc, []product.Input{
		{Name: "Lampu Meja", Category: "rumah", Price: 150000},
		{Name: "Kursi Kayu", Category: "rumah", Price: 450000},
		{Name: "Lampu Lantai", Category: "dekorasi", Price: 300000},
	})
	ctx := context.Background()

	res, err := svc.List(ctx, product.ListParams{Page: 1, Limit: 10, Search: "lampu"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || len(res.Items) != 2 {
		t.Fatalf("search total=%d items=%d", res.Total, len(res.Items))
	}

	res, err = svc.List(ctx, product.ListParams{Page: 1, Limit: 10, Sort: "-price"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 3 {
		t.Fatalf("total=%d", res.Total)
	}
	if res.Items[0].Price != 450000 || res.Items[2].Price != 150000 {
		t.Fatalf("order=%+v", res.Items)
	}

	res, err = svc.List(ctx, product.ListParams{Page: 1, Limit: 10, Categories: []string{"dekorasi"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 || res.Items[0].Name != "Lampu Lantai" {
		t.Fatalf("filter=%+v", res)
	}

	res, err = svc.List(ctx, product.ListParams{Page: 2, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 {
		t.Fatalf("page2 items=%d", len(res.Items))
	}
}

func TestProductUpdateAndDelete(t *testing.T) {
	svc := newProductFixture(t)
	created := seed(t, svc, []product.Input{{Name: "Meja", Category: "rumah", Price: 100000}})[0]
	ctx := context.Background()

	updated, err := svc.Update(ctx, created.ID, product.Input{
		Name: "Meja Besar", Category: "rumah", Price: 175000, Description: "kayu jati",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Meja Besar" || updated.Price != 175000 {
		t.Fatalf("updated=%+v", updated)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, created.ID); err == nil {
		t.Fatal("product survived delete")
	}
	if err := svc.Delete(ctx, created.ID); err == nil {
		t.Fatal("expected not found on second delete")
	}
}

func TestProductValidation(t *testing.T) {
	svc := newProductFixture(t)
	ctx := context.Background()

	cases := []struct {
		name  string
		in    product.Input
		field string
	}{
		{"empty name", product.Input{Category: "rumah", Price: 1}, "name"},
		{"empty category", product.Input{Name: "X", Price: 1}, "category"},
		{"negative price", product.Input{Name: "X", Category: "rumah", Price: -1}, "price"},
		{"bad photo url", product.Input{Name: "X", Category: "rumah", Price: 1, PhotoURL: "javascript:alert(1)"}, "photo_url"},
	}
	for _, tc := range cases {
		_, err := svc.Create(ctx, tc.in)
		if err == nil {
			t.Fatalf("%s accepted", tc.name)
		}
		apiErr, ok := err.(*httpx.Error)
		if !ok || apiErr.Fields[tc.field] == "" {
			t.Fatalf("%s: err=%v", tc.name, err)
		}
	}
}

var _ = store.ErrNotFound
