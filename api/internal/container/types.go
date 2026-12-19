package container

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	StatusCreating = "creating"
	StatusRunning  = "running"
	StatusStopped  = "stopped"
	StatusFailed   = "failed"

	FailureRuntimeUnavailable = "runtime_unavailable"
	FailureCreateFailed       = "create_failed"
	FailureStartFailed        = "start_failed"
	FailureStopFailed         = "stop_failed"
	FailureRestartFailed      = "restart_failed"
	FailureRuntimeMissing     = "runtime_missing"
	FailureContainerExited    = "container_exited"
	FailureCreateInterrupted  = "create_interrupted"
)

var (
	ErrNotFound             = errors.New("container not found")
	ErrNameTaken            = errors.New("container name taken")
	ErrLimitReached         = errors.New("container limit reached")
	ErrContainerUnavailable = errors.New("container unavailable")
	ErrRuntimeUnavailable   = errors.New("container runtime unavailable")
	ErrRuntimeMissing       = errors.New("container runtime missing")
	ErrRuntimeError         = errors.New("container runtime error")
	ErrTemplateNotFound     = errors.New("container template not found")
)

// Template is an allowlisted container image recipe.
type Template struct {
	ID               string
	DisplayName      string
	Description      string
	Image            string
	ContainerPort    *int
	Command          []string
	DefaultCPUMillis int
	DefaultMemoryMB  int
	IsActive         bool
}

// Deployment is one user-owned container instance.
type Deployment struct {
	ID                  uuid.UUID
	UserID              uuid.UUID
	TemplateID          string
	TemplateDisplayName string
	Image               string
	Name                string
	ContainerID         *string
	Status              string
	FailureCode         *string
	CPUMillis           int
	MemoryMB            int
	ContainerPort       *int
	HostPort            *int
	CreatedAt           time.Time
	UpdatedAt           time.Time
	StartedAt           *time.Time
	StoppedAt           *time.Time
}

// CreateInput carries the client-writable fields for a new deployment.
type CreateInput struct {
	Name       string
	TemplateID string
	CPUMillis  *int
	MemoryMB   *int
}

// CreateParams is the validated create request.
type CreateParams struct {
	Name      string
	CPUMillis int
	MemoryMB  int
}

// ValidationError maps invalid input to field-level messages.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "data tidak valid" }

// AccessURL returns the public URL for a deployment that publishes a port.
func (d Deployment) AccessURL(publicHost string) *string {
	if d.ContainerPort == nil || d.HostPort == nil || *d.HostPort <= 0 {
		return nil
	}
	url := fmt.Sprintf("http://%s:%d", publicHost, *d.HostPort)
	return &url
}
