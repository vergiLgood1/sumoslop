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
	"sumoslop/api/internal/store/storetest"
)

func newContainerFixture(t *testing.T, maxPerUser int, rt Runtime) (*Service, *store.Pool, uuid.UUID, uuid.UUID) {
	t.Helper()
	pool := storetest.Open(t)
	storetest.Lock(t, pool)
	storetest.Reset(t, pool)
	storetest.SeedContainerTemplates(t, pool)
	ctx := context.Background()

	createUser := func(email, name string) uuid.UUID {
		u, err := store.CreateUser(ctx, pool, store.CreateUserInput{
			Email: email, Name: name, PasswordHash: "x",
		})
		if err != nil {
			t.Fatalf("create user: %v", err)
		}
		if err := store.CreateWalletForUser(ctx, pool, u.ID); err != nil {
			t.Fatalf("create wallet: %v", err)
		}
		return u.ID
	}
	userID := createUser("container@example.com", "Container User")
	otherID := createUser("other-container@example.com", "Other User")
	return NewService(pool, rt, maxPerUser), pool, userID, otherID
}

func TestListTemplatesActiveSeeded(t *testing.T) {
	svc, pool, _, _ := newContainerFixture(t, 3, newFakeRuntime())
	ctx := context.Background()

	templates, err := svc.ListTemplates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 3 {
		t.Fatalf("templates = %d, want 3", len(templates))
	}
	byID := map[string]Template{}
	for _, tpl := range templates {
		byID[tpl.ID] = tpl
	}
	nginx, ok := byID["nginx"]
	if !ok || nginx.DisplayName != "Nginx Web Server" || nginx.Image != "nginx:1.27-alpine" ||
		nginx.ContainerPort == nil || *nginx.ContainerPort != 80 ||
		nginx.DefaultCPUMillis != 250 || nginx.DefaultMemoryMB != 128 || !nginx.IsActive ||
		len(nginx.Command) != 0 {
		t.Fatalf("nginx = %+v", nginx)
	}
	redis, ok := byID["redis"]
	if !ok || redis.Image != "redis:7-alpine" || redis.ContainerPort == nil || *redis.ContainerPort != 6379 {
		t.Fatalf("redis = %+v", redis)
	}
	worker, ok := byID["worker"]
	if !ok || worker.Image != "alpine:3.20" || worker.ContainerPort != nil ||
		len(worker.Command) != 3 || worker.Command[0] != "sh" {
		t.Fatalf("worker = %+v", worker)
	}

	if _, err := pool.Exec(ctx, `UPDATE container_templates SET is_active=false WHERE id='redis'`); err != nil {
		t.Fatal(err)
	}
	templates, err = svc.ListTemplates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 2 {
		t.Fatalf("active templates = %d, want 2", len(templates))
	}
	for _, tpl := range templates {
		if tpl.ID == "redis" {
			t.Fatal("inactive template returned")
		}
	}
}

func TestCreateDeploymentSuccess(t *testing.T) {
	rt := newFakeRuntime()
	rt.createID = "cid-123"
	rt.inspectInfo = RuntimeInfo{Running: true, Status: "running", HostPort: 18080}
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	d, err := svc.Create(ctx, userID, CreateInput{Name: "web-saya", TemplateID: "nginx"})
	if err != nil {
		t.Fatal(err)
	}
	calls := rt.Calls()
	wantCalls := []string{"EnsureImage", "Create", "Start", "Inspect"}
	if len(calls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", calls, wantCalls)
	}
	for i := range wantCalls {
		if calls[i] != wantCalls[i] {
			t.Fatalf("calls = %v, want %v", calls, wantCalls)
		}
	}

	if d.ID == uuid.Nil || d.Status != StatusRunning || d.Name != "web-saya" ||
		d.TemplateID != "nginx" || d.TemplateDisplayName != "Nginx Web Server" ||
		d.Image != "nginx:1.27-alpine" || d.CPUMillis != 250 || d.MemoryMB != 128 ||
		d.ContainerID == nil || *d.ContainerID != "cid-123" ||
		d.HostPort == nil || *d.HostPort != 18080 ||
		d.ContainerPort == nil || *d.ContainerPort != 80 ||
		d.FailureCode != nil || d.StartedAt == nil || d.StoppedAt != nil {
		t.Fatalf("deployment = %+v", d)
	}
	if rt.lastSpec.Name != "sumoslop-"+d.ID.String() ||
		rt.lastSpec.Image != "nginx:1.27-alpine" ||
		rt.lastSpec.CPUMillis != 250 || rt.lastSpec.MemoryMB != 128 ||
		rt.lastSpec.ContainerPort == nil || *rt.lastSpec.ContainerPort != 80 ||
		rt.lastSpec.DeploymentID != d.ID || rt.lastSpec.UserID != userID {
		t.Fatalf("create spec = %+v", rt.lastSpec)
	}
	accessURL := d.AccessURL("localhost")
	if accessURL == nil || *accessURL != "http://localhost:18080" {
		t.Fatalf("access_url = %v", accessURL)
	}

	var status, containerID string
	var cpu, mem, hostPort int
	if err := pool.QueryRow(ctx, `SELECT status, container_id, cpu_millis, memory_mb, host_port
		FROM containers WHERE id=$1`, d.ID).Scan(&status, &containerID, &cpu, &mem, &hostPort); err != nil {
		t.Fatal(err)
	}
	if status != StatusRunning || containerID != "cid-123" || cpu != 250 || mem != 128 || hostPort != 18080 {
		t.Fatalf("row status=%q container=%q cpu=%d mem=%d host=%d", status, containerID, cpu, mem, hostPort)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs
		WHERE action='container.created' AND target=$1 AND actor_id=$2 AND meta IS NULL`,
		d.ID.String(), userID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("audit count = %d", auditCount)
	}
}

func TestCreateRuntimeFailureCleansUp(t *testing.T) {
	cases := []struct {
		name    string
		rtErr   error
		wantErr error
	}{
		{name: "unavailable", rtErr: ErrRuntimeUnavailable, wantErr: ErrRuntimeUnavailable},
		{name: "generic", rtErr: errors.New("engine exploded"), wantErr: ErrRuntimeError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rt := newFakeRuntime()
			rt.createID = "abc"
			rt.startErr = tc.rtErr
			svc, pool, userID, _ := newContainerFixture(t, 3, rt)
			ctx := context.Background()

			_, err := svc.Create(ctx, userID, CreateInput{Name: "web-saya", TemplateID: "nginx"})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			removeIDs := rt.RemoveIDs()
			if len(removeIDs) != 1 || removeIDs[0] != "abc" {
				t.Fatalf("removed = %v, want [abc]", removeIDs)
			}
			var count int
			if err := pool.QueryRow(ctx, `SELECT count(*) FROM containers`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("containers remaining = %d", count)
			}
		})
	}
}

func TestCreatePersistsContainerIDBeforeStart(t *testing.T) {
	rt := newFakeRuntime()
	rt.createID = "cid-early"
	rt.startEntered = make(chan struct{})
	rt.startRelease = make(chan struct{})
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	type result struct {
		d   Deployment
		err error
	}
	done := make(chan result, 1)
	go func() {
		d, err := svc.Create(ctx, userID, CreateInput{Name: "web-early", TemplateID: "nginx"})
		done <- result{d, err}
	}()
	select {
	case <-rt.startEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("create did not reach Start")
	}

	var containerID string
	if err := pool.QueryRow(ctx, `SELECT container_id FROM containers WHERE name='web-early'`).Scan(&containerID); err != nil {
		t.Fatal(err)
	}
	if containerID != "cid-early" {
		t.Fatalf("container_id during Start = %q, want cid-early", containerID)
	}
	close(rt.startRelease)

	select {
	case res := <-done:
		if res.err != nil || res.d.Status != StatusRunning {
			t.Fatalf("create result = %+v err=%v", res.d, res.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("create did not finish")
	}
}

func TestCreateSerializesWithDelete(t *testing.T) {
	rt := newFakeRuntime()
	rt.createID = "cid-race"
	rt.ensureEntered = make(chan struct{})
	rt.ensureRelease = make(chan struct{})
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	type result struct {
		d   Deployment
		err error
	}
	createDone := make(chan result, 1)
	go func() {
		d, err := svc.Create(ctx, userID, CreateInput{Name: "web-race", TemplateID: "nginx"})
		createDone <- result{d, err}
	}()
	select {
	case <-rt.ensureEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("create did not reach runtime")
	}

	var id uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM containers WHERE user_id=$1 AND name='web-race'`, userID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	deleteDone := make(chan error, 1)
	go func() {
		deleteDone <- svc.Delete(ctx, userID, id)
	}()
	select {
	case err := <-deleteDone:
		t.Fatalf("delete finished before create released lock: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	close(rt.ensureRelease)

	select {
	case res := <-createDone:
		if res.err != nil || res.d.ID != id || res.d.Status != StatusRunning {
			t.Fatalf("create result = %+v err=%v", res.d, res.err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("create did not finish")
	}
	select {
	case err := <-deleteDone:
		if err != nil {
			t.Fatalf("delete err = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("delete did not finish after create")
	}
	removeIDs := rt.RemoveIDs()
	if len(removeIDs) != 1 || removeIDs[0] != "cid-race" {
		t.Fatalf("removed = %v, want [cid-race]", removeIDs)
	}
	if _, err := getDeploymentForUser(ctx, pool, userID, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("row after delete err = %v, want ErrNotFound", err)
	}
}

func TestCreateQuotaAndConcurrent(t *testing.T) {
	t.Run("sequential quota", func(t *testing.T) {
		rt := newFakeRuntime()
		svc, _, userID, _ := newContainerFixture(t, 1, rt)
		ctx := context.Background()

		if _, err := svc.Create(ctx, userID, CreateInput{Name: "satu", TemplateID: "nginx"}); err != nil {
			t.Fatal(err)
		}
		callsBefore := len(rt.Calls())
		if _, err := svc.Create(ctx, userID, CreateInput{Name: "dua", TemplateID: "redis"}); !errors.Is(err, ErrLimitReached) {
			t.Fatalf("second create err = %v, want ErrLimitReached", err)
		}
		if got := len(rt.Calls()); got != callsBefore {
			t.Fatalf("runtime called for over-quota create: %d -> %d", callsBefore, got)
		}
	})

	t.Run("concurrent quota", func(t *testing.T) {
		rt := newFakeRuntime()
		rt.ensureEntered = make(chan struct{})
		rt.ensureRelease = make(chan struct{})
		svc, pool, userID, _ := newContainerFixture(t, 1, rt)
		ctx := context.Background()

		type result struct {
			d   Deployment
			err error
		}
		first := make(chan result, 1)
		second := make(chan result, 1)

		go func() {
			d, err := svc.Create(ctx, userID, CreateInput{Name: "satu", TemplateID: "nginx"})
			first <- result{d, err}
		}()
		select {
		case <-rt.ensureEntered:
		case <-time.After(3 * time.Second):
			t.Fatal("first create did not reach runtime")
		}

		go func() {
			d, err := svc.Create(ctx, userID, CreateInput{Name: "dua", TemplateID: "nginx"})
			second <- result{d, err}
		}()

		select {
		case res := <-second:
			if !errors.Is(res.err, ErrLimitReached) {
				t.Fatalf("second create err = %v, want ErrLimitReached", res.err)
			}
		case <-time.After(3 * time.Second):
			close(rt.ensureRelease)
			t.Fatal("second create did not return while first blocked")
		}
		close(rt.ensureRelease)

		select {
		case res := <-first:
			if res.err != nil {
				t.Fatalf("first create err = %v", res.err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("first create did not finish")
		}

		var count int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM containers WHERE user_id=$1`, userID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("container rows = %d, want 1", count)
		}
	})
}

func TestCreateNameUniquePerUser(t *testing.T) {
	rt := newFakeRuntime()
	svc, _, userID, otherID := newContainerFixture(t, 5, rt)
	ctx := context.Background()

	if _, err := svc.Create(ctx, userID, CreateInput{Name: "web-saya", TemplateID: "nginx"}); err != nil {
		t.Fatal(err)
	}
	callsBefore := len(rt.Calls())
	if _, err := svc.Create(ctx, userID, CreateInput{Name: "web-saya", TemplateID: "redis"}); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("duplicate name err = %v, want ErrNameTaken", err)
	}
	if got := len(rt.Calls()); got != callsBefore {
		t.Fatalf("runtime called for duplicate name")
	}
	if _, err := svc.Create(ctx, otherID, CreateInput{Name: "web-saya", TemplateID: "redis"}); err != nil {
		t.Fatalf("other user same name err = %v", err)
	}
}

func TestCreateValidationAndTemplate(t *testing.T) {
	rt := newFakeRuntime()
	svc, pool, userID, _ := newContainerFixture(t, 5, rt)
	ctx := context.Background()

	expectField := func(t *testing.T, err error, field string) {
		t.Helper()
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("err = %v, want *ValidationError", err)
		}
		if ve.Fields[field] == "" {
			t.Fatalf("fields = %v, want %s", ve.Fields, field)
		}
	}

	_, err := svc.Create(ctx, userID, CreateInput{Name: "Bad Name", TemplateID: "nginx"})
	expectField(t, err, "name")

	_, err = svc.Create(ctx, userID, CreateInput{Name: "web-cpu", TemplateID: "nginx", CPUMillis: intPtr(249)})
	expectField(t, err, "cpu_millis")

	_, err = svc.Create(ctx, userID, CreateInput{Name: "web-mem", TemplateID: "nginx", MemoryMB: intPtr(2049)})
	expectField(t, err, "memory_mb")

	_, err = svc.Create(ctx, userID, CreateInput{Name: "web-missing", TemplateID: "missing"})
	expectField(t, err, "template_id")

	if _, err := pool.Exec(ctx, `UPDATE container_templates SET is_active=false WHERE id='redis'`); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Create(ctx, userID, CreateInput{Name: "web-inactive", TemplateID: "redis"})
	expectField(t, err, "template_id")

	if len(rt.Calls()) != 0 {
		t.Fatalf("runtime called during validation: %v", rt.Calls())
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM containers`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("container rows = %d after validation failures", count)
	}

	d, err := svc.Create(ctx, userID, CreateInput{
		Name: "web-500", TemplateID: "nginx", CPUMillis: intPtr(500), MemoryMB: intPtr(256),
	})
	if err != nil {
		t.Fatal(err)
	}
	if d.CPUMillis != 500 || d.MemoryMB != 256 {
		t.Fatalf("deployment resources = %+v", d)
	}
	var cpu, mem int
	if err := pool.QueryRow(ctx, `SELECT cpu_millis, memory_mb FROM containers WHERE id=$1`, d.ID).Scan(&cpu, &mem); err != nil {
		t.Fatal(err)
	}
	if cpu != 500 || mem != 256 {
		t.Fatalf("stored resources cpu=%d mem=%d", cpu, mem)
	}
}

func TestCreateAuditNoRawRuntimeError(t *testing.T) {
	const secret = "raw-secret-runtime-detail"
	rt := newFakeRuntime()
	rt.startErr = errors.New(secret)
	svc, pool, userID, _ := newContainerFixture(t, 3, rt)
	ctx := context.Background()

	_, err := svc.Create(ctx, userID, CreateInput{Name: "web-saya", TemplateID: "nginx"})
	if !errors.Is(err, ErrRuntimeError) {
		t.Fatalf("err = %v, want ErrRuntimeError", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("returned error leaked raw runtime detail: %v", err)
	}
	var leaked int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs
		WHERE COALESCE(meta::text,'') LIKE '%'||$1||'%' OR COALESCE(target,'') LIKE '%'||$1||'%'`, secret).
		Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatalf("audit rows leaked raw runtime detail: %d", leaked)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM containers`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 0 {
		t.Fatalf("container rows after failure = %d", rows)
	}
}
