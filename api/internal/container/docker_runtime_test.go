package container

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"testing"
	"time"

	dockertypes "github.com/docker/docker/api/types/container"
	dockerclient "github.com/docker/docker/client"
	"github.com/docker/docker/errdefs"
	"github.com/docker/go-connections/nat"
	"github.com/google/uuid"
)

func TestContainerName(t *testing.T) {
	id := uuid.MustParse("123e4567-e89b-12d3-a456-426614174000")
	if got := containerName(id); got != "sumoslop-123e4567-e89b-12d3-a456-426614174000" {
		t.Fatalf("containerName = %q", got)
	}
}

func TestHostConfigForSpec(t *testing.T) {
	port := 80
	cfg := hostConfigForSpec(CreateSpec{
		Image:         "nginx:1.27-alpine",
		CPUMillis:     500,
		MemoryMB:      256,
		ContainerPort: &port,
	}, "127.0.0.1")

	if cfg.NanoCPUs != 500_000_000 {
		t.Fatalf("NanoCPUs = %d", cfg.NanoCPUs)
	}
	if cfg.Memory != 256*1024*1024 {
		t.Fatalf("Memory = %d", cfg.Memory)
	}
	if cfg.MemorySwap != cfg.Memory {
		t.Fatalf("MemorySwap = %d, want %d", cfg.MemorySwap, cfg.Memory)
	}
	if cfg.PidsLimit == nil || *cfg.PidsLimit != 128 {
		t.Fatalf("PidsLimit = %v", cfg.PidsLimit)
	}
	if cfg.Privileged {
		t.Fatal("Privileged = true")
	}
	if len(cfg.SecurityOpt) != 1 || cfg.SecurityOpt[0] != "no-new-privileges" {
		t.Fatalf("SecurityOpt = %v", cfg.SecurityOpt)
	}
	if cfg.AutoRemove {
		t.Fatal("AutoRemove = true")
	}
	if len(cfg.Binds) != 0 || len(cfg.Mounts) != 0 {
		t.Fatalf("unexpected binds/mounts: %v %v", cfg.Binds, cfg.Mounts)
	}

	bindings := cfg.PortBindings[nat.Port("80/tcp")]
	if len(bindings) != 1 || bindings[0].HostIP != "127.0.0.1" || bindings[0].HostPort != "" {
		t.Fatalf("PortBindings = %#v", cfg.PortBindings)
	}

	noPort := hostConfigForSpec(CreateSpec{CPUMillis: 250, MemoryMB: 128}, "127.0.0.1")
	if len(noPort.PortBindings) != 0 {
		t.Fatalf("PortBindings without port = %#v", noPort.PortBindings)
	}
}

func TestRuntimeInfoFromInspect(t *testing.T) {
	inspect := dockertypes.InspectResponse{
		ContainerJSONBase: &dockertypes.ContainerJSONBase{
			State: &dockertypes.State{
				Status:    "exited",
				Running:   false,
				ExitCode:  137,
				OOMKilled: true,
			},
		},
		NetworkSettings: &dockertypes.NetworkSettings{
			NetworkSettingsBase: dockertypes.NetworkSettingsBase{
				Ports: nat.PortMap{
					nat.Port("80/tcp"): {{HostIP: "127.0.0.1", HostPort: "18080"}},
				},
			},
		},
	}

	info := runtimeInfoFromInspect(inspect)
	if info.Running || info.Status != "exited" || info.ExitCode != 137 || !info.OOMKilled || info.HostPort != 18080 {
		t.Fatalf("info = %+v", info)
	}

	empty := runtimeInfoFromInspect(dockertypes.InspectResponse{})
	if empty != (RuntimeInfo{}) {
		t.Fatalf("empty info = %+v", empty)
	}
}

func TestFirstHostPort(t *testing.T) {
	ports := nat.PortMap{
		nat.Port("80/tcp"): {{HostIP: "127.0.0.1", HostPort: "18080"}},
	}
	if got := firstHostPort(ports); got != 18080 {
		t.Fatalf("firstHostPort = %d", got)
	}
	if got := firstHostPort(nat.PortMap{}); got != 0 {
		t.Fatalf("empty firstHostPort = %d", got)
	}
	if got := firstHostPort(nat.PortMap{nat.Port("80/tcp"): {{HostPort: "invalid"}}}); got != 0 {
		t.Fatalf("invalid firstHostPort = %d", got)
	}
}

func TestNormalizeRuntimeError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"nil", nil, nil},
		{"not found", errdefs.NotFound(errors.New("missing")), ErrRuntimeMissing},
		{"unavailable", errdefs.Unavailable(errors.New("daemon unavailable")), ErrRuntimeUnavailable},
		{"connection failed", dockerclient.ErrorConnectionFailed("unix:///missing.sock"), ErrRuntimeUnavailable},
		{"connection refused", fmt.Errorf("dial unix: %w", syscall.ECONNREFUSED), ErrRuntimeUnavailable},
		{"deadline exceeded", fmt.Errorf("request: %w", context.DeadlineExceeded), ErrRuntimeError},
		{"canceled", fmt.Errorf("request: %w", context.Canceled), ErrRuntimeError},
		{"other", errors.New("boom secret detail"), ErrRuntimeError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeRuntimeError(tc.err)
			if !errors.Is(got, tc.want) {
				t.Fatalf("normalize(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestUnavailableRuntime(t *testing.T) {
	ctx := t.Context()
	r := UnavailableRuntime{}
	calls := []error{
		r.EnsureImage(ctx, "nginx"),
		func() error { _, err := r.Create(ctx, CreateSpec{}); return err }(),
		r.Start(ctx, "id"),
		r.Stop(ctx, "id", time.Second),
		r.Restart(ctx, "id", time.Second),
		r.Remove(ctx, "id"),
		func() error { _, err := r.Inspect(ctx, "id"); return err }(),
	}
	for i, err := range calls {
		if !errors.Is(err, ErrRuntimeUnavailable) {
			t.Fatalf("call %d = %v", i, err)
		}
	}
}
