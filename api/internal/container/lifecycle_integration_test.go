//go:build integration

package container

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/store"
)

func strPtr(v string) *string { return &v }

func seedDeployment(t *testing.T, pool *store.Pool, userID uuid.UUID, name, status string, containerID *string) Deployment {
	t.Helper()
	ctx := context.Background()
	id := uuid.New()
	var startedAt, stoppedAt *time.Time
	now := time.Now().UTC()
	if status == StatusRunning {
		startedAt = &now
	}
	if status == StatusStopped {
		stoppedAt = &now
	}
	if _, err := pool.Exec(ctx, `INSERT INTO containers
		(id, user_id, template_id, name, status, container_id, cpu_millis, memory_mb,
		 container_port, host_port, started_at, stopped_at)
		VALUES ($1, $2, 'nginx', $3, $4, $5, 250, 128, 80, 18080, $6, $7)`,
		id, userID, name, status, containerID, startedAt, stoppedAt); err != nil {
		t.Fatalf("seed deployment: %v", err)
	}
	d, err := getDeploymentForUser(ctx, pool, userID, id)
	if err != nil {
		t.Fatalf("load seeded deployment: %v", err)
	}
	return d
}

func deploymentState(t *testing.T, pool *store.Pool, id uuid.UUID) (status, failureCode string, startedAt, stoppedAt *time.Time) {
	t.Helper()
	var failure *string
	if err := pool.QueryRow(context.Background(), `SELECT status, failure_code, started_at, stopped_at
		FROM containers WHERE id=$1`, id).Scan(&status, &failure, &startedAt, &stoppedAt); err != nil {
		t.Fatalf("load deployment state: %v", err)
	}
	if failure != nil {
		failureCode = *failure
	}
	return status, failureCode, startedAt, stoppedAt
}

func auditCount(t *testing.T, pool *store.Pool, action string, target uuid.UUID) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_logs
		WHERE action=$1 AND target=$2`, action, target.String()).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestStartStopRestartIdempotentAndAudit(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	d := seedDeployment(t, pool, userID, "web-life", StatusStopped, strPtr("cid-life"))

	started, err := svc.Start(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if started.Status != StatusRunning || started.StartedAt == nil || started.StoppedAt != nil {
		t.Fatalf("started = %+v", started)
	}
	if len(rt.Calls()) != 1 || rt.Calls()[0] != "Start" {
		t.Fatalf("calls after start = %v", rt.Calls())
	}

	rt.inspectInfo = RuntimeInfo{Running: true, Status: "running"}
	again, err := svc.Start(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Status != StatusRunning || !again.StartedAt.Equal(*started.StartedAt) {
		t.Fatalf("idempotent start = %+v, first = %+v", again, started)
	}
	if calls := rt.Calls(); len(calls) != 2 || calls[0] != "Start" || calls[1] != "Inspect" {
		t.Fatalf("idempotent start calls = %v", calls)
	}

	stopped, err := svc.Stop(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stopped.Status != StatusStopped || stopped.StoppedAt == nil {
		t.Fatalf("stopped = %+v", stopped)
	}
	if calls := rt.Calls(); len(calls) != 3 || calls[2] != "Stop" {
		t.Fatalf("calls after stop = %v", calls)
	}

	rt.inspectInfo = RuntimeInfo{Running: false, Status: "exited"}
	againStopped, err := svc.Stop(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if againStopped.Status != StatusStopped {
		t.Fatalf("idempotent stop = %+v", againStopped)
	}
	if calls := rt.Calls(); len(calls) != 4 || calls[3] != "Inspect" {
		t.Fatalf("idempotent stop calls = %v", calls)
	}

	if _, err := pool.Exec(ctx, `UPDATE containers SET status='failed', failure_code='start_failed' WHERE id=$1`, d.ID); err != nil {
		t.Fatal(err)
	}
	restarted, err := svc.Restart(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Status != StatusRunning || restarted.FailureCode != nil ||
		restarted.StoppedAt != nil || restarted.StartedAt == nil {
		t.Fatalf("restarted = %+v", restarted)
	}
	calls := rt.Calls()
	if len(calls) != 5 || calls[4] != "Restart" {
		t.Fatalf("calls after restart = %v", calls)
	}

	if got := auditCount(t, pool, "container.started", d.ID); got != 1 {
		t.Fatalf("started audit = %d", got)
	}
	if got := auditCount(t, pool, "container.stopped", d.ID); got != 1 {
		t.Fatalf("stopped audit = %d", got)
	}
	if got := auditCount(t, pool, "container.restarted", d.ID); got != 1 {
		t.Fatalf("restarted audit = %d", got)
	}
}

func TestStartReconcilesStaleRunningStatus(t *testing.T) {
	rt := newFakeRuntime()
	rt.inspectInfo = RuntimeInfo{Running: false, Status: "exited"}
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	d := seedDeployment(t, pool, userID, "web-stale-run", StatusRunning, strPtr("cid-stale-run"))
	started, err := svc.Start(ctx, userID, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if started.Status != StatusRunning || started.StartedAt == nil {
		t.Fatalf("started = %+v", started)
	}
	if calls := rt.Calls(); len(calls) != 2 || calls[0] != "Inspect" || calls[1] != "Start" {
		t.Fatalf("calls = %v, want [Inspect Start]", calls)
	}

	rt.inspectErr = ErrRuntimeMissing
	if _, err := svc.Start(ctx, userID, d.ID); !errors.Is(err, ErrContainerUnavailable) {
		t.Fatalf("start missing err = %v, want ErrContainerUnavailable", err)
	}
	status, failure, _, _ := deploymentState(t, pool, d.ID)
	if status != StatusFailed || failure != FailureRuntimeMissing {
		t.Fatalf("state = %s/%s, want failed/runtime_missing", status, failure)
	}
}

func TestStartMissingContainer(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	d := seedDeployment(t, pool, userID, "web-missing", StatusStopped, strPtr("cid-missing"))
	rt.startErr = ErrRuntimeMissing
	if _, err := svc.Start(ctx, userID, d.ID); !errors.Is(err, ErrContainerUnavailable) {
		t.Fatalf("start missing err = %v, want ErrContainerUnavailable", err)
	}
	status, failure, _, _ := deploymentState(t, pool, d.ID)
	if status != StatusFailed || failure != FailureRuntimeMissing {
		t.Fatalf("state = %s/%s, want failed/runtime_missing", status, failure)
	}

	rt.startErr = nil
	beforeCalls := len(rt.Calls())
	noID := seedDeployment(t, pool, userID, "web-noid", StatusStopped, nil)
	if _, err := svc.Start(ctx, userID, noID.ID); !errors.Is(err, ErrContainerUnavailable) {
		t.Fatalf("start nil container err = %v, want ErrContainerUnavailable", err)
	}
	status, failure, _, _ = deploymentState(t, pool, noID.ID)
	if status != StatusFailed || failure != FailureRuntimeMissing {
		t.Fatalf("no-id state = %s/%s, want failed/runtime_missing", status, failure)
	}
	if got := len(rt.Calls()); got != beforeCalls {
		t.Fatalf("runtime called for nil container id: %v", rt.Calls())
	}
}

func TestRuntimeUnavailablePersistsFailureAndKeepsDeleteRow(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, _ := newContainerFixture(t, 5, rt)
	ctx := context.Background()

	stopRow := seedDeployment(t, pool, userID, "web-stop", StatusRunning, strPtr("cid-stop"))
	rt.stopErr = ErrRuntimeUnavailable
	if _, err := svc.Stop(ctx, userID, stopRow.ID); !errors.Is(err, ErrRuntimeUnavailable) {
		t.Fatalf("stop err = %v, want ErrRuntimeUnavailable", err)
	}
	status, failure, _, _ := deploymentState(t, pool, stopRow.ID)
	if status != StatusFailed || failure != FailureRuntimeUnavailable {
		t.Fatalf("stop state = %s/%s, want failed/runtime_unavailable", status, failure)
	}

	deleteRow := seedDeployment(t, pool, userID, "web-delete", StatusRunning, strPtr("cid-delete"))
	rt.removeErr = ErrRuntimeUnavailable
	if err := svc.Delete(ctx, userID, deleteRow.ID); !errors.Is(err, ErrRuntimeUnavailable) {
		t.Fatalf("delete err = %v, want ErrRuntimeUnavailable", err)
	}
	if _, err := getDeploymentForUser(ctx, pool, userID, deleteRow.ID); err != nil {
		t.Fatalf("delete failure removed row: %v", err)
	}
	if got := auditCount(t, pool, "container.deleted", deleteRow.ID); got != 0 {
		t.Fatalf("delete failure wrote audit: %d", got)
	}

	restartRow := seedDeployment(t, pool, userID, "web-restart", StatusRunning, strPtr("cid-restart"))
	rt.restartErr = errors.New("raw restart secret")
	if _, err := svc.Restart(ctx, userID, restartRow.ID); !errors.Is(err, ErrRuntimeError) {
		t.Fatalf("restart err = %v, want ErrRuntimeError", err)
	}
	status, failure, _, _ = deploymentState(t, pool, restartRow.ID)
	if status != StatusFailed || failure != FailureRestartFailed {
		t.Fatalf("restart state = %s/%s, want failed/restart_failed", status, failure)
	}
	if strings.Contains(failure, "secret") {
		t.Fatalf("failure code leaked raw error: %q", failure)
	}
}

func TestDeleteRemovesRuntimeAndRow(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, otherID := newContainerFixture(t, 5, rt)
	ctx := context.Background()

	d := seedDeployment(t, pool, userID, "web-del", StatusRunning, strPtr("cid-del"))
	if err := svc.Delete(ctx, userID, d.ID); err != nil {
		t.Fatal(err)
	}
	removeIDs := rt.RemoveIDs()
	if len(removeIDs) != 1 || removeIDs[0] != "cid-del" {
		t.Fatalf("remove ids = %v, want [cid-del]", removeIDs)
	}
	if _, err := getDeploymentForUser(ctx, pool, userID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted row load err = %v, want ErrNotFound", err)
	}
	if got := auditCount(t, pool, "container.deleted", d.ID); got != 1 {
		t.Fatalf("delete audit = %d", got)
	}

	rt.removeErr = ErrRuntimeMissing
	gone := seedDeployment(t, pool, userID, "web-gone", StatusRunning, strPtr("cid-gone"))
	if err := svc.Delete(ctx, userID, gone.ID); err != nil {
		t.Fatalf("delete runtime missing err = %v", err)
	}
	removeIDs = rt.RemoveIDs()
	if len(removeIDs) != 2 || removeIDs[1] != "cid-gone" {
		t.Fatalf("remove ids = %v, want second cid-gone", removeIDs)
	}
	if _, err := getDeploymentForUser(ctx, pool, userID, gone.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("row after runtime missing delete err = %v, want ErrNotFound", err)
	}
	if got := auditCount(t, pool, "container.deleted", gone.ID); got != 1 {
		t.Fatalf("delete missing audit = %d", got)
	}

	rt.removeErr = nil
	callsBefore := len(rt.Calls())
	if err := svc.Delete(ctx, userID, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown delete err = %v, want ErrNotFound", err)
	}
	foreign := seedDeployment(t, pool, userID, "web-foreign", StatusRunning, strPtr("cid-foreign"))
	if err := svc.Delete(ctx, otherID, foreign.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign delete err = %v, want ErrNotFound", err)
	}
	if got := len(rt.Calls()); got != callsBefore {
		t.Fatalf("runtime called for unknown/foreign delete: %v", rt.Calls())
	}
}

func TestLifecycleOwnership(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, otherID := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	d := seedDeployment(t, pool, userID, "web-own", StatusRunning, strPtr("cid-own"))

	if _, err := svc.Start(ctx, otherID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign start err = %v", err)
	}
	if _, err := svc.Stop(ctx, otherID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign stop err = %v", err)
	}
	if _, err := svc.Restart(ctx, otherID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign restart err = %v", err)
	}
	if err := svc.Delete(ctx, otherID, d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign delete err = %v", err)
	}
	if len(rt.Calls()) != 0 || len(rt.RemoveIDs()) != 0 {
		t.Fatalf("runtime called on foreign lifecycle: calls=%v removes=%v", rt.Calls(), rt.RemoveIDs())
	}
}

func TestLifecycleSerialisesSameDeployment(t *testing.T) {
	rt := newFakeRuntime()
	rt.startEntered = make(chan struct{})
	rt.startRelease = make(chan struct{})
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()
	d := seedDeployment(t, pool, userID, "web-lock", StatusStopped, strPtr("cid-lock"))

	type result struct {
		d   Deployment
		err error
	}
	startCh := make(chan result, 1)
	go func() {
		res, err := svc.Start(ctx, userID, d.ID)
		startCh <- result{res, err}
	}()
	select {
	case <-rt.startEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("start did not reach runtime")
	}

	stopCh := make(chan result, 1)
	go func() {
		res, err := svc.Stop(ctx, userID, d.ID)
		stopCh <- result{res, err}
	}()

	time.Sleep(150 * time.Millisecond)
	for _, call := range rt.Calls() {
		if call == "Stop" {
			t.Fatalf("stop runtime call started before start finished: %v", rt.Calls())
		}
	}
	close(rt.startRelease)

	select {
	case res := <-startCh:
		if res.err != nil || res.d.Status != StatusRunning {
			t.Fatalf("start result = %+v err=%v", res.d, res.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("start did not finish")
	}
	select {
	case res := <-stopCh:
		if res.err != nil || res.d.Status != StatusStopped {
			t.Fatalf("stop result = %+v err=%v", res.d, res.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("stop did not finish")
	}

	calls := rt.Calls()
	if len(calls) != 2 || calls[0] != "Start" || calls[1] != "Stop" {
		t.Fatalf("serialized calls = %v, want [Start Stop]", calls)
	}
}
