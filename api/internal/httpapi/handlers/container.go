package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"sumoslop/api/internal/container"
	"sumoslop/api/internal/httpapi/middleware"
	"sumoslop/api/internal/httpx"
)

// ContainerService is the console-facing container deployment domain surface.
type ContainerService interface {
	ListTemplates(ctx context.Context) ([]container.Template, error)
	List(ctx context.Context, userID uuid.UUID) ([]container.Deployment, error)
	Get(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
	Create(ctx context.Context, userID uuid.UUID, in container.CreateInput) (container.Deployment, error)
	Start(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
	Stop(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
	Restart(ctx context.Context, userID, id uuid.UUID) (container.Deployment, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

// Container bundles the console container handlers.
type Container struct {
	svc        ContainerService
	publicHost string
}

// NewContainer builds the console container handler set.
func NewContainer(svc ContainerService, publicHost string) *Container {
	return &Container{svc: svc, publicHost: publicHost}
}

func containerIDParam(r *http.Request) (uuid.UUID, error) {
	raw := chi.URLParam(r, "id")
	if raw == "" {
		raw = r.PathValue("id")
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, httpx.NotFound()
	}
	return id, nil
}

func decodeCreateInput(w http.ResponseWriter, r *http.Request) (container.CreateInput, error) {
	var in struct {
		Name       string `json:"name"`
		TemplateID string `json:"template_id"`
		CPUMillis  *int   `json:"cpu_millis"`
		MemoryMB   *int   `json:"memory_mb"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&in); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return container.CreateInput{}, httpx.BadRequest("body terlalu besar")
		}
		return container.CreateInput{}, httpx.BadRequest("body tidak valid")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return container.CreateInput{}, httpx.BadRequest("body tidak valid")
	}
	return container.CreateInput{
		Name:       in.Name,
		TemplateID: in.TemplateID,
		CPUMillis:  in.CPUMillis,
		MemoryMB:   in.MemoryMB,
	}, nil
}

func templateJSON(t container.Template) map[string]any {
	return map[string]any{
		"id":                 t.ID,
		"display_name":       t.DisplayName,
		"description":        t.Description,
		"image":              t.Image,
		"container_port":     t.ContainerPort,
		"default_cpu_millis": t.DefaultCPUMillis,
		"default_memory_mb":  t.DefaultMemoryMB,
		"is_active":          t.IsActive,
	}
}

func deploymentJSON(d container.Deployment, publicHost string) map[string]any {
	return map[string]any{
		"id":                    d.ID,
		"name":                  d.Name,
		"template_id":           d.TemplateID,
		"template_display_name": d.TemplateDisplayName,
		"image":                 d.Image,
		"status":                d.Status,
		"failure_code":          d.FailureCode,
		"cpu_millis":            d.CPUMillis,
		"memory_mb":             d.MemoryMB,
		"container_port":        d.ContainerPort,
		"host_port":             d.HostPort,
		"access_url":            d.AccessURL(publicHost),
		"created_at":            d.CreatedAt,
		"updated_at":            d.UpdatedAt,
		"started_at":            d.StartedAt,
		"stopped_at":            d.StoppedAt,
	}
}

func writeContainerError(w http.ResponseWriter, err error) {
	var validationErr *container.ValidationError
	if errors.As(err, &validationErr) {
		httpx.Fail(w, http.StatusUnprocessableEntity, "data tidak valid", validationErr.Fields)
		return
	}
	switch {
	case errors.Is(err, container.ErrNameTaken):
		httpx.Fail(w, http.StatusConflict, "nama container sudah dipakai",
			map[string]string{"code": "name_taken"})
	case errors.Is(err, container.ErrLimitReached):
		httpx.Fail(w, http.StatusConflict, "batas jumlah container tercapai",
			map[string]string{"code": "container_limit_reached"})
	case errors.Is(err, container.ErrContainerUnavailable):
		httpx.Fail(w, http.StatusConflict, "container tidak tersedia di runtime",
			map[string]string{"code": "container_unavailable"})
	case errors.Is(err, container.ErrRuntimeUnavailable):
		httpx.Fail(w, http.StatusServiceUnavailable, "runtime container tidak tersedia",
			map[string]string{"code": "runtime_unavailable"})
	case errors.Is(err, container.ErrRuntimeError):
		httpx.Fail(w, http.StatusBadGateway, "operasi container gagal di runtime",
			map[string]string{"code": "runtime_error"})
	case errors.Is(err, container.ErrNotFound):
		httpx.WriteError(w, httpx.NotFound())
	default:
		httpx.WriteError(w, err)
	}
}

// ListTemplates lists the active allowlisted container templates.
func (h *Container) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := h.svc.ListTemplates(r.Context())
	if err != nil {
		writeContainerError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(templates))
	for _, t := range templates {
		items = append(items, templateJSON(t))
	}
	httpx.OK(w, items)
}

// List returns the caller's deployments.
func (h *Container) List(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	deployments, err := h.svc.List(r.Context(), u.ID)
	if err != nil {
		writeContainerError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(deployments))
	for _, d := range deployments {
		items = append(items, deploymentJSON(d, h.publicHost))
	}
	httpx.OK(w, items)
}

// Get returns one deployment owned by the caller.
func (h *Container) Get(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	id, err := containerIDParam(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	d, err := h.svc.Get(r.Context(), u.ID, id)
	if err != nil {
		writeContainerError(w, err)
		return
	}
	httpx.OK(w, deploymentJSON(d, h.publicHost))
}

// Create provisions and starts a new container deployment.
func (h *Container) Create(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	in, err := decodeCreateInput(w, r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	d, err := h.svc.Create(r.Context(), u.ID, in)
	if err != nil {
		writeContainerError(w, err)
		return
	}
	httpx.Created(w, deploymentJSON(d, h.publicHost))
}

// Start starts a stopped deployment.
func (h *Container) Start(w http.ResponseWriter, r *http.Request) {
	h.lifecycle(w, r, h.svc.Start)
}

// Stop stops a deployment.
func (h *Container) Stop(w http.ResponseWriter, r *http.Request) {
	h.lifecycle(w, r, h.svc.Stop)
}

// Restart restarts a deployment.
func (h *Container) Restart(w http.ResponseWriter, r *http.Request) {
	h.lifecycle(w, r, h.svc.Restart)
}

func (h *Container) lifecycle(
	w http.ResponseWriter,
	r *http.Request,
	action func(context.Context, uuid.UUID, uuid.UUID) (container.Deployment, error),
) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	id, err := containerIDParam(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	d, err := action(r.Context(), u.ID, id)
	if err != nil {
		writeContainerError(w, err)
		return
	}
	httpx.OK(w, deploymentJSON(d, h.publicHost))
}

// Delete removes a deployment and its runtime container.
func (h *Container) Delete(w http.ResponseWriter, r *http.Request) {
	u, ok := middleware.UserFrom(r.Context())
	if !ok {
		httpx.WriteError(w, httpx.Unauthorized())
		return
	}
	id, err := containerIDParam(r)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), u.ID, id); err != nil {
		writeContainerError(w, err)
		return
	}
	httpx.OK(w, map[string]any{"id": id.String(), "deleted": true})
}
