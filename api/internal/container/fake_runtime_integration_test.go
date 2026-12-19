//go:build integration

package container

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

type fakeRuntime struct {
	mu sync.Mutex

	calls     []string
	removeIDs []string
	createID  string
	lastSpec  CreateSpec

	ensureErr  error
	createErr  error
	startErr   error
	stopErr    error
	restartErr error
	removeErr  error
	inspectErr error

	inspectInfo RuntimeInfo

	ensureEntered chan struct{}
	ensureRelease chan struct{}
	startEntered  chan struct{}
	startRelease  chan struct{}
}

func newFakeRuntime() *fakeRuntime {
	return &fakeRuntime{}
}

func (f *fakeRuntime) record(call string) {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	f.mu.Unlock()
}

func (f *fakeRuntime) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.calls))
	copy(out, f.calls)
	return out
}

func (f *fakeRuntime) RemoveIDs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.removeIDs))
	copy(out, f.removeIDs)
	return out
}

func (f *fakeRuntime) EnsureImage(ctx context.Context, image string) error {
	f.record("EnsureImage")
	if f.ensureEntered != nil {
		f.ensureEntered <- struct{}{}
	}
	if f.ensureRelease != nil {
		<-f.ensureRelease
	}
	return f.ensureErr
}

func (f *fakeRuntime) Create(ctx context.Context, spec CreateSpec) (string, error) {
	f.record("Create")
	f.mu.Lock()
	f.lastSpec = spec
	f.mu.Unlock()
	if f.createErr != nil {
		return "", f.createErr
	}
	if f.createID != "" {
		return f.createID, nil
	}
	return "cid-" + uuid.NewString(), nil
}

func (f *fakeRuntime) Start(ctx context.Context, containerID string) error {
	f.record("Start")
	if f.startEntered != nil {
		f.startEntered <- struct{}{}
	}
	if f.startRelease != nil {
		<-f.startRelease
	}
	return f.startErr
}

func (f *fakeRuntime) Stop(ctx context.Context, containerID string, timeout time.Duration) error {
	f.record("Stop")
	return f.stopErr
}

func (f *fakeRuntime) Restart(ctx context.Context, containerID string, timeout time.Duration) error {
	f.record("Restart")
	if f.startEntered != nil {
		f.startEntered <- struct{}{}
	}
	if f.startRelease != nil {
		<-f.startRelease
	}
	return f.restartErr
}

func (f *fakeRuntime) Remove(ctx context.Context, containerID string) error {
	f.record("Remove")
	f.mu.Lock()
	f.removeIDs = append(f.removeIDs, containerID)
	f.mu.Unlock()
	return f.removeErr
}

func (f *fakeRuntime) Inspect(ctx context.Context, containerID string) (RuntimeInfo, error) {
	f.record("Inspect")
	if f.inspectErr != nil {
		return RuntimeInfo{}, f.inspectErr
	}
	return f.inspectInfo, nil
}
