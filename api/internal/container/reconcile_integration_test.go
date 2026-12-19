//go:build integration

package container

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func inspectCallCount(rt *fakeRuntime) int {
	n := 0
	for _, call := range rt.Calls() {
		if call == "Inspect" {
			n++
		}
	}
	return n
}

func TestGetReconcilesRuntimeStatus(t *testing.T) {
	rt := newFakeRuntime()
	rt.inspectInfo = RuntimeInfo{Running: false, Status: "exited", ExitCode: 1}
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	d := seedDeployment(t, pool, userID, "web-exit", StatusRunning, strPtr("cid-exit"))

	got, err := svc.Get(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusFailed || got.FailureCode == nil || *got.FailureCode != FailureContainerExited ||
		got.StoppedAt == nil {
		t.Fatalf("reconciled deployment = %+v", got)
	}
	status, failure, _, stoppedAt := deploymentState(t, pool, d.ID)
	if status != StatusFailed || failure != FailureContainerExited || stoppedAt == nil {
		t.Fatalf("DB state = %s/%s stopped=%v", status, failure, stoppedAt)
	}
}

func TestGetReconcilesMissingContainer(t *testing.T) {
	rt := newFakeRuntime()
	rt.inspectErr = ErrRuntimeMissing
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	d := seedDeployment(t, pool, userID, "web-missing-runtime", StatusRunning, strPtr("cid-missing"))

	got, err := svc.Get(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusFailed || got.FailureCode == nil || *got.FailureCode != FailureRuntimeMissing ||
		got.StoppedAt == nil {
		t.Fatalf("reconciled deployment = %+v", got)
	}
	status, failure, _, _ := deploymentState(t, pool, d.ID)
	if status != StatusFailed || failure != FailureRuntimeMissing {
		t.Fatalf("DB state = %s/%s", status, failure)
	}
}

func TestListKeepsStoredStatusWhenRuntimeUnavailable(t *testing.T) {
	rt := newFakeRuntime()
	rt.inspectErr = ErrRuntimeUnavailable
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	first := seedDeployment(t, pool, userID, "web-one", StatusRunning, strPtr("cid-one"))
	second := seedDeployment(t, pool, userID, "web-two", StatusStopped, strPtr("cid-two"))

	items, err := svc.List(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	byID := map[string]Deployment{}
	for _, item := range items {
		byID[item.ID.String()] = item
	}
	if got := byID[first.ID.String()]; got.Status != StatusRunning || got.FailureCode != nil {
		t.Fatalf("first = %+v", got)
	}
	if got := byID[second.ID.String()]; got.Status != StatusStopped || got.FailureCode != nil {
		t.Fatalf("second = %+v", got)
	}
	if got := inspectCallCount(rt); got != 1 {
		t.Fatalf("inspect calls = %d, want 1 (stop after first unavailable)", got)
	}
	ids := []uuid.UUID{first.ID, second.ID}
	for i, id := range ids {
		status, failure, _, _ := deploymentState(t, pool, id)
		want := StatusRunning
		if i == 1 {
			want = StatusStopped
		}
		if status != want || failure != "" {
			t.Fatalf("DB row %s = %s/%s, want %s", id, status, failure, want)
		}
	}

	got, err := svc.Get(ctx, userID, first.ID)
	if err != nil {
		t.Fatalf("Get with runtime unavailable err = %v", err)
	}
	if got.Status != StatusRunning {
		t.Fatalf("Get status = %q", got.Status)
	}
}

func TestStaleCreatingMarkedFailedOnRead(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	old := seedDeployment(t, pool, userID, "web-old", StatusCreating, nil)
	if _, err := pool.Exec(ctx, `UPDATE containers SET created_at = now() - interval '3 minutes' WHERE id=$1`, old.ID); err != nil {
		t.Fatal(err)
	}
	fresh := seedDeployment(t, pool, userID, "web-fresh", StatusCreating, nil)

	items, err := svc.List(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Deployment{}
	for _, item := range items {
		byID[item.ID.String()] = item
	}
	oldGot := byID[old.ID.String()]
	if oldGot.Status != StatusFailed || oldGot.FailureCode == nil ||
		*oldGot.FailureCode != FailureCreateInterrupted {
		t.Fatalf("stale item = %+v", oldGot)
	}
	freshGot := byID[fresh.ID.String()]
	if freshGot.Status != StatusCreating || freshGot.FailureCode != nil {
		t.Fatalf("fresh item = %+v", freshGot)
	}
	status, failure, _, _ := deploymentState(t, pool, old.ID)
	if status != StatusFailed || failure != FailureCreateInterrupted {
		t.Fatalf("stale DB row = %s/%s", status, failure)
	}

	staleGet := seedDeployment(t, pool, userID, "web-stale-get", StatusCreating, nil)
	if _, err := pool.Exec(ctx, `UPDATE containers SET created_at = now() - interval '3 minutes' WHERE id=$1`, staleGet.ID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.Get(ctx, userID, staleGet.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusFailed || got.FailureCode == nil ||
		*got.FailureCode != FailureCreateInterrupted {
		t.Fatalf("stale Get = %+v", got)
	}

	if err := svc.Delete(ctx, userID, staleGet.ID); err != nil {
		t.Fatalf("delete stale failed row: %v", err)
	}
	if _, err := getDeploymentForUser(ctx, pool, userID, staleGet.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("stale row after delete err = %v, want ErrNotFound", err)
	}
	if len(rt.Calls()) != 0 {
		t.Fatalf("runtime called for nil container-id rows: %v", rt.Calls())
	}
}

func TestListAndGetOwnership(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, otherID := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	d := seedDeployment(t, pool, userID, "web-owned", StatusRunning, strPtr("cid-owned"))

	items, err := svc.List(ctx, otherID)
	if err != nil {
		t.Fatal(err)
	}
	if items == nil {
		t.Fatal("list returned nil slice")
	}
	if len(items) != 0 {
		t.Fatalf("foreign list = %+v", items)
	}
	if _, err := svc.Get(ctx, otherID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign Get err = %v, want ErrNotFound", err)
	}
	if len(rt.Calls()) != 0 {
		t.Fatalf("runtime called for foreign reads: %v", rt.Calls())
	}
}
