package container

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strconv"
	"syscall"
	"time"

	dockertypes "github.com/docker/docker/api/types/container"
	dockerimage "github.com/docker/docker/api/types/image"
	dockerclient "github.com/docker/docker/client"
	"github.com/docker/docker/errdefs"
	"github.com/docker/go-connections/nat"
	"github.com/google/uuid"
)

// DockerRuntime implements Runtime against a Docker Engine daemon.
type DockerRuntime struct {
	client   *dockerclient.Client
	bindHost string
}

// NewDockerRuntime creates a Docker Engine client from DOCKER_HOST and the
// default Unix socket. It does not contact the daemon until an operation runs.
func NewDockerRuntime(bindHost string) (*DockerRuntime, error) {
	cli, err := dockerclient.NewClientWithOpts(
		dockerclient.FromEnv,
		dockerclient.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return nil, err
	}
	return &DockerRuntime{client: cli, bindHost: bindHost}, nil
}

func containerName(deploymentID uuid.UUID) string {
	return "sumoslop-" + deploymentID.String()
}

func hostConfigForSpec(spec CreateSpec, bindHost string) *dockertypes.HostConfig {
	memoryBytes := int64(spec.MemoryMB) * 1024 * 1024
	pidsLimit := int64(128)
	cfg := &dockertypes.HostConfig{
		Resources: dockertypes.Resources{
			NanoCPUs:   int64(spec.CPUMillis) * 1_000_000,
			Memory:     memoryBytes,
			MemorySwap: memoryBytes,
			PidsLimit:  &pidsLimit,
		},
		SecurityOpt: []string{"no-new-privileges"},
	}
	if spec.ContainerPort != nil && *spec.ContainerPort > 0 {
		port := nat.Port(fmt.Sprintf("%d/tcp", *spec.ContainerPort))
		cfg.PortBindings = nat.PortMap{
			port: {{HostIP: bindHost, HostPort: ""}},
		}
	}
	return cfg
}

func runtimeInfoFromInspect(inspect dockertypes.InspectResponse) RuntimeInfo {
	var info RuntimeInfo
	if inspect.ContainerJSONBase != nil && inspect.State != nil {
		info.Running = inspect.State.Running
		info.Status = string(inspect.State.Status)
		info.ExitCode = inspect.State.ExitCode
		info.OOMKilled = inspect.State.OOMKilled
	}
	if inspect.NetworkSettings != nil {
		info.HostPort = firstHostPort(inspect.NetworkSettings.Ports)
	}
	return info
}

func firstHostPort(ports nat.PortMap) int {
	keys := make([]string, 0, len(ports))
	for port := range ports {
		keys = append(keys, string(port))
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, binding := range ports[nat.Port(key)] {
			port, err := strconv.Atoi(binding.HostPort)
			if err == nil && port > 0 {
				return port
			}
		}
	}
	return 0
}

func normalizeRuntimeError(err error) error {
	if err == nil {
		return nil
	}
	if errdefs.IsNotFound(err) {
		return ErrRuntimeMissing
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return ErrRuntimeError
	}
	if dockerclient.IsErrConnectionFailed(err) || errdefs.IsUnavailable(err) || isConnectionError(err) {
		return ErrRuntimeUnavailable
	}
	return ErrRuntimeError
}

func isConnectionError(err error) bool {
	if errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ENOENT) ||
		errors.Is(err, syscall.EACCES) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}

func (r *DockerRuntime) EnsureImage(ctx context.Context, image string) error {
	if _, err := r.client.ImageInspect(ctx, image); err == nil {
		return nil
	} else if normalized := normalizeRuntimeError(err); !errors.Is(normalized, ErrRuntimeMissing) {
		return normalized
	}

	pull, err := r.client.ImagePull(ctx, image, dockerimage.PullOptions{})
	if err != nil {
		return normalizeRuntimeError(err)
	}
	_, copyErr := io.Copy(io.Discard, pull)
	closeErr := pull.Close()
	if copyErr != nil {
		return normalizeRuntimeError(copyErr)
	}
	if closeErr != nil {
		return normalizeRuntimeError(closeErr)
	}

	if _, err := r.client.ImageInspect(ctx, image); err != nil {
		return normalizeRuntimeError(err)
	}
	return nil
}

func (r *DockerRuntime) Create(ctx context.Context, spec CreateSpec) (string, error) {
	containerCfg := &dockertypes.Config{
		Image: spec.Image,
		Cmd:   spec.Command,
		Labels: map[string]string{
			"sumoslop.managed":       "true",
			"sumoslop.deployment_id": spec.DeploymentID.String(),
			"sumoslop.user_id":       spec.UserID.String(),
		},
	}
	if spec.ContainerPort != nil && *spec.ContainerPort > 0 {
		port := nat.Port(fmt.Sprintf("%d/tcp", *spec.ContainerPort))
		containerCfg.ExposedPorts = nat.PortSet{port: struct{}{}}
	}
	resp, err := r.client.ContainerCreate(
		ctx,
		containerCfg,
		hostConfigForSpec(spec, r.bindHost),
		nil,
		nil,
		spec.Name,
	)
	if err != nil {
		return "", normalizeRuntimeError(err)
	}
	return resp.ID, nil
}

func (r *DockerRuntime) Start(ctx context.Context, containerID string) error {
	if err := r.client.ContainerStart(ctx, containerID, dockertypes.StartOptions{}); err != nil {
		return normalizeRuntimeError(err)
	}
	return nil
}

func (r *DockerRuntime) Stop(ctx context.Context, containerID string, timeout time.Duration) error {
	secs := int(timeout / time.Second)
	if err := r.client.ContainerStop(ctx, containerID, dockertypes.StopOptions{Timeout: &secs}); err != nil {
		return normalizeRuntimeError(err)
	}
	return nil
}

func (r *DockerRuntime) Restart(ctx context.Context, containerID string, timeout time.Duration) error {
	secs := int(timeout / time.Second)
	if err := r.client.ContainerRestart(ctx, containerID, dockertypes.StopOptions{Timeout: &secs}); err != nil {
		return normalizeRuntimeError(err)
	}
	return nil
}

func (r *DockerRuntime) Remove(ctx context.Context, containerID string) error {
	if err := r.client.ContainerRemove(ctx, containerID, dockertypes.RemoveOptions{Force: true}); err != nil {
		return normalizeRuntimeError(err)
	}
	return nil
}

func (r *DockerRuntime) Inspect(ctx context.Context, containerID string) (RuntimeInfo, error) {
	inspect, err := r.client.ContainerInspect(ctx, containerID)
	if err != nil {
		return RuntimeInfo{}, normalizeRuntimeError(err)
	}
	return runtimeInfoFromInspect(inspect), nil
}
