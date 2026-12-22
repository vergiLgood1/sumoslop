//go:build integration

package ai_test

import (
	"context"
	"testing"
)

func TestListActiveModelsIncludesVisionFlag(t *testing.T) {
	svc, _, _, _ := newBillingFixture(t, 0)
	models, err := svc.ListActiveModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range models {
		if m.ID == "test-model" {
			found = true
			if !m.SupportsVision {
				t.Fatal("test-model SupportsVision = false, want true")
			}
		}
	}
	if !found {
		t.Fatal("test-model not found")
	}
}
