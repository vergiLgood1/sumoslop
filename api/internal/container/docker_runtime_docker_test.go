//go:build docker

package container

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDockerRuntimeRealDaemon(t *testing.T) {
	if os.Getenv("DOCKER_TEST") != "1" {
		t.Skip("set DOCKER_TEST=1 to run against the local Docker daemon")
	}
	rt, err := NewDockerRuntime("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	id := uuid.New()

	if err := rt.EnsureImage(ctx, "alpine:3.20"); err != nil {
		t.Fatalf("EnsureImage: %v", err)
	}
	containerID, err := rt.Create(ctx, CreateSpec{
		Name:         containerName(id),
		Image:        "alpine:3.20",
		Command:      []string{"sh", "-c", "sleep 30"},
		CPUMillis:    250,
		MemoryMB:     128,
		DeploymentID: id,
		UserID:       uuid.New(),
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer func() {
		_ = rt.Remove(t.Context(), containerID)
	}()

	if err := rt.Start(ctx, containerID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	info, err := rt.Inspect(ctx, containerID)
	if err != nil || !info.Running {
		t.Fatalf("Inspect after start = %+v, %v", info, err)
	}

	if err := rt.Stop(ctx, containerID, 5*time.Second); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	info, err = rt.Inspect(ctx, containerID)
	if err != nil || info.Running {
		t.Fatalf("Inspect after stop = %+v, %v", info, err)
	}

	if err := rt.Restart(ctx, containerID, 5*time.Second); err != nil {
		t.Fatalf("Restart: %v", err)
	}
	info, err = rt.Inspect(ctx, containerID)
	if err != nil || !info.Running {
		t.Fatalf("Inspect after restart = %+v, %v", info, err)
	}

	if err := rt.Remove(ctx, containerID); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := rt.Inspect(ctx, containerID); !errors.Is(err, ErrRuntimeMissing) {
		t.Fatalf("Inspect after remove = %v, want ErrRuntimeMissing", err)
	}
}
