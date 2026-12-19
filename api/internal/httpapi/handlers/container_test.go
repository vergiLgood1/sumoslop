package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"sumoslop/api/internal/container"
	"sumoslop/api/internal/httpapi/handlers"
	"sumoslop/api/internal/httpapi/middleware"
)

type fakeContainerService struct {
	templates    []container.Template
	templatesErr error
	deployments  []container.Deployment
	listErr      error
	deployment   container.Deployment
	getErr       error
	createErr    error
	startErr     error
	stopErr      error
	restartErr   error
	deleteErr    error

	lastUserID   uuid.UUID
	lastID       uuid.UUID
	lastCreate   container.CreateInput
	lastAction   string
	createCalled int
	actionCalled int
	deleteCalled int
}

func (f *fakeContainerService) ListTemplates(ctx context.Context) ([]container.Template, error) {
	return f.templates, f.templatesErr
}

func (f *fakeContainerService) List(ctx context.Context, userID uuid.UUID) ([]container.Deployment, error) {
	f.lastUserID = userID
	return f.deployments, f.listErr
}

func (f *fakeContainerService) Get(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	f.lastUserID, f.lastID = userID, id
	return f.deployment, f.getErr
}

func (f *fakeContainerService) Create(ctx context.Context, userID uuid.UUID, in container.CreateInput) (container.Deployment, error) {
	f.createCalled++
	f.lastUserID = userID
	f.lastCreate = in
	return f.deployment, f.createErr
}

func (f *fakeContainerService) Start(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	f.actionCalled++
	f.lastAction = "start"
	f.lastUserID, f.lastID = userID, id
	return f.deployment, f.startErr
}

func (f *fakeContainerService) Stop(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	f.actionCalled++
	f.lastAction = "stop"
	f.lastUserID, f.lastID = userID, id
	return f.deployment, f.stopErr
}

func (f *fakeContainerService) Restart(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error) {
	f.actionCalled++
	f.lastAction = "restart"
	f.lastUserID, f.lastID = userID, id
	return f.deployment, f.restartErr
}

func (f *fakeContainerService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	f.deleteCalled++
	f.lastUserID, f.lastID = userID, id
	return f.deleteErr
}

func newContainerServer(t *testing.T, fake *fakeContainerService) http.Handler {
	t.Helper()
	h := handlers.NewContainer(fake, "localhost")
	mux := http.NewServeMux()
	auth := middleware.RequireAuth(fakeAuth{}, "sumoslop_session")
	mux.Handle("GET /api/v1/container-templates", auth(http.HandlerFunc(h.ListTemplates)))
	mux.Handle("GET /api/v1/containers", auth(http.HandlerFunc(h.List)))
	mux.Handle("POST /api/v1/containers", auth(http.HandlerFunc(h.Create)))
	mux.Handle("GET /api/v1/containers/{id}", auth(http.HandlerFunc(h.Get)))
	mux.Handle("POST /api/v1/containers/{id}/start", auth(http.HandlerFunc(h.Start)))
	mux.Handle("POST /api/v1/containers/{id}/stop", auth(http.HandlerFunc(h.Stop)))
	mux.Handle("POST /api/v1/containers/{id}/restart", auth(http.HandlerFunc(h.Restart)))
	mux.Handle("DELETE /api/v1/containers/{id}", auth(http.HandlerFunc(h.Delete)))
	return mux
}

func containerIntPtr(v int) *int { return &v }

func fixedDeployment() container.Deployment {
	created := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	updated := created.Add(time.Minute)
	started := created.Add(30 * time.Second)
	containerID := "cid-fixed"
	return container.Deployment{
		ID:                  uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
		UserID:              fixedUser.ID,
		TemplateID:          "nginx",
		TemplateDisplayName: "Nginx Web Server",
		Image:               "nginx:1.27-alpine",
		Name:                "web-saya",
		ContainerID:         &containerID,
		Status:              container.StatusRunning,
		CPUMillis:           250,
		MemoryMB:            128,
		ContainerPort:       containerIntPtr(80),
		HostPort:            containerIntPtr(18080),
		CreatedAt:           created,
		UpdatedAt:           updated,
		StartedAt:           &started,
	}
}

func TestContainerTemplatesEnvelope(t *testing.T) {
	port := 80
	fake := &fakeContainerService{templates: []container.Template{{
		ID: "nginx", DisplayName: "Nginx Web Server", Description: "web",
		Image: "nginx:1.27-alpine", ContainerPort: &port, Command: []string{},
		DefaultCPUMillis: 250, DefaultMemoryMB: 128, IsActive: true,
	}}}
	rec := httptest.NewRecorder()
	newContainerServer(t, fake).ServeHTTP(rec, authedRequest("GET", "/api/v1/container-templates", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := decodeBody(t, rec)
	if body["success"] != true {
		t.Fatalf("body=%s", rec.Body)
	}
	data := body["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("data=%v", data)
	}
	item := data[0].(map[string]any)
	if item["id"] != "nginx" || item["display_name"] != "Nginx Web Server" ||
		item["description"] != "web" || item["image"] != "nginx:1.27-alpine" ||
		item["container_port"].(float64) != 8e1 ||
		item["default_cpu_millis"].(float64) != 250 ||
		item["default_memory_mb"].(float64) != 128 || item["is_active"] != true {
		t.Fatalf("template=%v", item)
	}
	if _, ok := item["command"]; ok {
		t.Fatalf("command should not be exposed: %v", item)
	}
}

func TestContainerListShapeAndAccessURL(t *testing.T) {
	withURL := fixedDeployment()
	withoutURL := fixedDeployment()
	withoutURL.ID = uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc")
	withoutURL.Name = "worker-saya"
	withoutURL.HostPort = nil
	withoutURL.ContainerPort = nil
	withoutURL.StartedAt = nil

	fake := &fakeContainerService{deployments: []container.Deployment{withURL, withoutURL}}
	srv := newContainerServer(t, fake)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/containers", ""))
	if rec.Code != 200 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	body := decodeBody(t, rec)
	data := body["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("data=%v", data)
	}
	first := data[0].(map[string]any)
	if first["access_url"] != "http://localhost:18080" {
		t.Fatalf("access_url=%v", first["access_url"])
	}
	for _, key := range []string{
		"id", "name", "template_id", "template_display_name", "image", "status",
		"failure_code", "cpu_millis", "memory_mb", "container_port", "host_port",
		"access_url", "created_at", "updated_at", "started_at", "stopped_at",
	} {
		if _, ok := first[key]; !ok {
			t.Fatalf("missing key %s in %v", key, first)
		}
	}
	second := data[1].(map[string]any)
	if second["access_url"] != nil {
		t.Fatalf("access_url without port = %v", second["access_url"])
	}
	if second["started_at"] != nil || second["stopped_at"] != nil {
		t.Fatalf("nil timestamps = %v", second)
	}

	fake.deployments = []container.Deployment{}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("GET", "/api/v1/containers", ""))
	if rec.Code != 200 {
		t.Fatalf("empty code=%d body=%s", rec.Code, rec.Body)
	}
	emptyBody := decodeBody(t, rec)
	emptyData, ok := emptyBody["data"].([]any)
	if !ok || len(emptyData) != 0 {
		t.Fatalf("empty data=%v", emptyBody["data"])
	}
	if _, ok := emptyBody["total"]; ok {
		t.Fatalf("unexpected total: %s", rec.Body)
	}
}

func TestContainerCreatePassesBodyAndValidation(t *testing.T) {
	fake := &fakeContainerService{deployment: fixedDeployment()}
	srv := newContainerServer(t, fake)
	rec := httptest.NewRecorder()
	body := `{"name":"web-saya","template_id":"nginx","cpu_millis":500,"memory_mb":256}`
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/containers", body))
	if rec.Code != 201 {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if fake.createCalled != 1 || fake.lastUserID != fixedUser.ID {
		t.Fatalf("create calls=%d user=%s", fake.createCalled, fake.lastUserID)
	}
	in := fake.lastCreate
	if in.Name != "web-saya" || in.TemplateID != "nginx" ||
		in.CPUMillis == nil || *in.CPUMillis != 500 ||
		in.MemoryMB == nil || *in.MemoryMB != 256 {
		t.Fatalf("create input = %+v", in)
	}
	created := decodeBody(t, rec)["data"].(map[string]any)
	if created["id"] != fixedDeployment().ID.String() || created["access_url"] != "http://localhost:18080" {
		t.Fatalf("created=%v", created)
	}

	fake = &fakeContainerService{deployment: fixedDeployment(), createErr: &container.ValidationError{
		Fields: map[string]string{"name": "nama tidak valid"},
	}}
	srv = newContainerServer(t, fake)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/containers",
		`{"name":"Bad","template_id":"nginx"}`))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("validation code=%d body=%s", rec.Code, rec.Body)
	}
	valBody := decodeBody(t, rec)
	errs := valBody["errors"].(map[string]any)
	if errs["name"] != "nama tidak valid" || valBody["message"] != "data tidak valid" {
		t.Fatalf("validation body=%s", rec.Body)
	}

	fake = &fakeContainerService{deployment: fixedDeployment()}
	srv = newContainerServer(t, fake)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/containers", `{"name":`))
	if rec.Code != http.StatusBadRequest || fake.createCalled != 0 {
		t.Fatalf("malformed code=%d calls=%d body=%s", rec.Code, fake.createCalled, rec.Body)
	}

	rec = httptest.NewRecorder()
	huge := `{"name":"` + strings.Repeat("a", 1<<20+100) + `"}`
	srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/containers", huge))
	if rec.Code != http.StatusBadRequest || fake.createCalled != 0 {
		t.Fatalf("oversized code=%d calls=%d", rec.Code, fake.createCalled)
	}
}

func TestContainerErrorMapping(t *testing.T) {
	id := fixedDeployment().ID
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"name taken", container.ErrNameTaken, 409, "name_taken"},
		{"limit", container.ErrLimitReached, 409, "container_limit_reached"},
		{"unavailable", container.ErrContainerUnavailable, 409, "container_unavailable"},
		{"runtime unavailable", container.ErrRuntimeUnavailable, 503, "runtime_unavailable"},
		{"runtime error", container.ErrRuntimeError, 502, "runtime_error"},
		{"not found", container.ErrNotFound, 404, ""},
		{"internal", errors.New("raw secret detail"), 500, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeContainerService{getErr: tc.err}
			rec := httptest.NewRecorder()
			newContainerServer(t, fake).ServeHTTP(rec,
				authedRequest("GET", "/api/v1/containers/"+id.String(), ""))
			if rec.Code != tc.wantStatus {
				t.Fatalf("code=%d, want %d, body=%s", rec.Code, tc.wantStatus, rec.Body)
			}
			if tc.err.Error() == "raw secret detail" && strings.Contains(rec.Body.String(), "raw secret detail") {
				t.Fatalf("leaked raw error: %s", rec.Body)
			}
			if tc.wantCode != "" {
				body := decodeBody(t, rec)
				errs := body["errors"].(map[string]any)
				if errs["code"] != tc.wantCode {
					t.Fatalf("code field=%v, want %q, body=%s", errs["code"], tc.wantCode, rec.Body)
				}
			}
		})
	}
}

func TestContainerLifecycleRoutes(t *testing.T) {
	id := fixedDeployment().ID
	fake := &fakeContainerService{deployment: fixedDeployment()}
	srv := newContainerServer(t, fake)
	for _, action := range []string{"start", "stop", "restart"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, authedRequest("POST", "/api/v1/containers/"+id.String()+"/"+action, ""))
		if rec.Code != 200 {
			t.Fatalf("%s code=%d body=%s", action, rec.Code, rec.Body)
		}
		if fake.lastAction != action || fake.lastID != id || fake.lastUserID != fixedUser.ID {
			t.Fatalf("%s call action=%q id=%s user=%s", action, fake.lastAction, fake.lastID, fake.lastUserID)
		}
		data := decodeBody(t, rec)["data"].(map[string]any)
		if data["id"] != id.String() || data["status"] != "running" {
			t.Fatalf("%s data=%v", action, data)
		}
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/containers/"+id.String(), ""))
	if rec.Code != 200 {
		t.Fatalf("delete code=%d body=%s", rec.Code, rec.Body)
	}
	if fake.deleteCalled != 1 || fake.lastID != id || fake.lastUserID != fixedUser.ID {
		t.Fatalf("delete calls=%d id=%s", fake.deleteCalled, fake.lastID)
	}
	delData := decodeBody(t, rec)["data"].(map[string]any)
	if delData["id"] != id.String() || delData["deleted"] != true {
		t.Fatalf("delete data=%v", delData)
	}

	callsBefore := fake.actionCalled + fake.deleteCalled
	for _, path := range []string{
		"/api/v1/containers/not-a-uuid",
		"/api/v1/containers/not-a-uuid/start",
		"/api/v1/containers/not-a-uuid/stop",
		"/api/v1/containers/not-a-uuid/restart",
	} {
		method := "POST"
		if path == "/api/v1/containers/not-a-uuid" {
			method = "GET"
		}
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, authedRequest(method, path, ""))
		if rec.Code != 404 {
			t.Fatalf("%s %s code=%d body=%s", method, path, rec.Code, rec.Body)
		}
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, authedRequest("DELETE", "/api/v1/containers/not-a-uuid", ""))
	if rec.Code != 404 {
		t.Fatalf("delete invalid id code=%d", rec.Code)
	}
	if fake.actionCalled+fake.deleteCalled != callsBefore {
		t.Fatalf("service called for invalid UUID: actions=%d deletes=%d", fake.actionCalled, fake.deleteCalled)
	}
}

func TestContainerRoutesRequireSession(t *testing.T) {
	id := fixedDeployment().ID.String()
	routes := []struct{ method, path string }{
		{"GET", "/api/v1/container-templates"},
		{"GET", "/api/v1/containers"},
		{"POST", "/api/v1/containers"},
		{"GET", "/api/v1/containers/" + id},
		{"POST", "/api/v1/containers/" + id + "/start"},
		{"POST", "/api/v1/containers/" + id + "/stop"},
		{"POST", "/api/v1/containers/" + id + "/restart"},
		{"DELETE", "/api/v1/containers/" + id},
	}
	srv := newContainerServer(t, &fakeContainerService{})
	for _, route := range routes {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(route.method, route.path, strings.NewReader(`{}`))
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s code=%d body=%s", route.method, route.path, rec.Code, rec.Body)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
	}
}
