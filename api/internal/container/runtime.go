package container

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CreateSpec is the allowlisted runtime configuration for a new container.
type CreateSpec struct {
	Name          string
	Image         string
	Command       []string
	CPUMillis     int
	MemoryMB      int
	ContainerPort *int
	DeploymentID  uuid.UUID
	UserID        uuid.UUID
}

// RuntimeInfo is the subset of container state the service reconciles.
type RuntimeInfo struct {
	Running   bool
	Status    string
	ExitCode  int
	OOMKilled bool
	HostPort  int
}

// Runtime is the container engine boundary. Implementations normalize engine
// failures to ErrRuntimeUnavailable, ErrRuntimeMissing, or ErrRuntimeError.
type Runtime interface {
	EnsureImage(ctx context.Context, image string) error
	Create(ctx context.Context, spec CreateSpec) (string, error)
	Start(ctx context.Context, containerID string) error
	Stop(ctx context.Context, containerID string, timeout time.Duration) error
	Restart(ctx context.Context, containerID string, timeout time.Duration) error
	Remove(ctx context.Context, containerID string) error
	Inspect(ctx context.Context, containerID string) (RuntimeInfo, error)
}

// UnavailableRuntime is used when the API runs without a Docker daemon.
type UnavailableRuntime struct{}

func (UnavailableRuntime) EnsureImage(context.Context, string) error {
	return ErrRuntimeUnavailable
}

func (UnavailableRuntime) Create(context.Context, CreateSpec) (string, error) {
	return "", ErrRuntimeUnavailable
}

func (UnavailableRuntime) Start(context.Context, string) error {
	return ErrRuntimeUnavailable
}

func (UnavailableRuntime) Stop(context.Context, string, time.Duration) error {
	return ErrRuntimeUnavailable
}

func (UnavailableRuntime) Restart(context.Context, string, time.Duration) error {
	return ErrRuntimeUnavailable
}

func (UnavailableRuntime) Remove(context.Context, string) error {
	return ErrRuntimeUnavailable
}

func (UnavailableRuntime) Inspect(context.Context, string) (RuntimeInfo, error) {
	return RuntimeInfo{}, ErrRuntimeUnavailable
}
