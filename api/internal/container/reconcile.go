package container

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

var errStopReconcile = errors.New("stop reconcile")

// List returns the caller's deployments after refreshing runtime status lazily.
func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]Deployment, error) {
	if err := s.markStaleCreating(ctx, userID, nil); err != nil {
		return nil, err
	}
	items, err := listDeployments(ctx, s.pool, userID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Deployment{}
	}
	for i := range items {
		err := s.reconcileOne(ctx, userID, &items[i])
		if errors.Is(err, errStopReconcile) {
			break
		}
		if err != nil {
			slog.Warn("container reconcile failed", "deployment_id", items[i].ID.String(), "err", err)
			continue
		}
	}
	return items, nil
}

// Get returns one deployment after refreshing its runtime status lazily.
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Deployment, error) {
	if err := s.markStaleCreating(ctx, userID, &id); err != nil {
		return Deployment{}, err
	}
	d, err := getDeploymentForUser(ctx, s.pool, userID, id)
	if err != nil {
		return Deployment{}, err
	}
	if err := s.reconcileOne(ctx, userID, &d); err != nil && !errors.Is(err, errStopReconcile) {
		return Deployment{}, err
	}
	return d, nil
}

func (s *Service) markStaleCreating(ctx context.Context, userID uuid.UUID, id *uuid.UUID) error {
	query := `UPDATE containers
		SET status = $2, failure_code = $3, updated_at = now()
		WHERE user_id = $1 AND status = 'creating'
			AND created_at < now() - interval '2 minutes'`
	args := []any{userID, StatusFailed, FailureCreateInterrupted}
	if id != nil {
		query += ` AND id = $4`
		args = append(args, *id)
	}
	_, err := s.pool.Exec(ctx, query, args...)
	return err
}

func reconcileOutcome(info RuntimeInfo) (string, *string) {
	if info.OOMKilled || info.ExitCode != 0 {
		code := FailureContainerExited
		return StatusFailed, &code
	}
	if info.Status == "running" || info.Status == "restarting" ||
		(info.Running && info.Status != "paused") {
		return StatusRunning, nil
	}
	return StatusStopped, nil
}

func sameStringPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (s *Service) persistRuntimeMissing(ctx context.Context, userID uuid.UUID, d *Deployment) error {
	if d.Status == StatusFailed && d.FailureCode != nil &&
		*d.FailureCode == FailureRuntimeMissing && d.StoppedAt != nil {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `UPDATE containers
		SET status = $3, failure_code = $4,
			stopped_at = COALESCE(stopped_at, now()), updated_at = now()
		WHERE id = $1 AND user_id = $2`,
		d.ID, userID, StatusFailed, FailureRuntimeMissing); err != nil {
		return err
	}
	updated, err := getDeploymentForUser(ctx, s.pool, userID, d.ID)
	if err != nil {
		return err
	}
	*d = updated
	return nil
}

func (s *Service) reconcileOne(ctx context.Context, userID uuid.UUID, d *Deployment) error {
	if d.ContainerID == nil || *d.ContainerID == "" {
		return nil
	}
	inspectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	info, err := s.runtime.Inspect(inspectCtx, *d.ContainerID)
	if err != nil {
		switch {
		case errors.Is(err, ErrRuntimeUnavailable):
			return errStopReconcile
		case errors.Is(err, ErrRuntimeMissing):
			return s.persistRuntimeMissing(ctx, userID, d)
		default:
			slog.Warn("container inspect failed", "deployment_id", d.ID.String(), "err", err)
			return nil
		}
	}

	status, failure := reconcileOutcome(info)
	hasNewHostPort := info.HostPort > 0 && (d.HostPort == nil || *d.HostPort != info.HostPort)
	statusChanged := d.Status != status
	failureChanged := !sameStringPtr(d.FailureCode, failure)
	startedNeeds := status == StatusRunning && d.StartedAt == nil
	stoppedNeedsClear := status == StatusRunning && d.StoppedAt != nil
	stoppedNeedsSet := status != StatusRunning && d.StoppedAt == nil
	if !statusChanged && !failureChanged && !hasNewHostPort &&
		!startedNeeds && !stoppedNeedsClear && !stoppedNeedsSet {
		return nil
	}

	var hostArg any
	if hasNewHostPort {
		hostArg = info.HostPort
	}
	var query string
	if status == StatusRunning {
		query = `UPDATE containers
			SET status = $3, failure_code = $4, host_port = COALESCE($5::integer, host_port),
				started_at = COALESCE(started_at, now()), stopped_at = NULL, updated_at = now()
			WHERE id = $1 AND user_id = $2`
	} else {
		query = `UPDATE containers
			SET status = $3, failure_code = $4, host_port = COALESCE($5::integer, host_port),
				stopped_at = COALESCE(stopped_at, now()), updated_at = now()
			WHERE id = $1 AND user_id = $2`
	}
	if _, err := s.pool.Exec(ctx, query, d.ID, userID, status, failure, hostArg); err != nil {
		return err
	}
	updated, err := getDeploymentForUser(ctx, s.pool, userID, d.ID)
	if err != nil {
		return err
	}
	*d = updated
	return nil
}
