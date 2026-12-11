package httpx

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListIncludesTotal(t *testing.T) {
	rec := httptest.NewRecorder()
	List(rec, []int{1, 2}, 7)
	var body struct {
		Success bool
		Total   int
		Data    []int
		Time    string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Success || body.Total != 7 || len(body.Data) != 2 {
		t.Fatalf("body=%s", rec.Body)
	}
	if _, err := time.Parse(time.RFC3339, body.Time); err != nil {
		t.Fatal(err)
	}
}

func TestOKOmitsTotal(t *testing.T) {
	rec := httptest.NewRecorder()
	OK(rec, map[string]string{"hello": "world"})
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["total"]; ok {
		t.Fatalf("total should be omitted: %s", rec.Body)
	}
}
