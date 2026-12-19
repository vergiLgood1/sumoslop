package container

import (
	"context"
	"encoding/binary"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sumoslop/api/internal/store"
)

const lifecycleTimeout = 15 * time.Second

func runTx(ctx context.Context, conn *pgxpool.Conn, fn func(pgx.Tx) error) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if rec := recover(); rec != nil {
			_ = tx.Rollback(ctx)
			panic(rec)
		}
	}()
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) withDeploymentLock(ctx context.Context, id uuid.UUID, fn func(context.Context, *pgxpool.Conn) error) error {
	key := int64(binary.BigEndian.Uint64(id[:8]))
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, key); err != nil {
		conn.Release()
		return err
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := conn.Exec(unlockCtx, `SELECT pg_advisory_unlock($1)`, key); err != nil {
			_ = conn.Hijack().Close(context.Background())
			return
		}
		conn.Release()
	}()
	return fn(ctx, conn)
}

func (s *Service) persistFailure(ctx context.Context, conn *pgxpool.Conn, userID, id uuid.UUID, actionCode string, runtimeErr error) error {
	slog.Warn("container lifecycle runtime failed",
		"action", actionCode, "deployment_id", id.String(), "err", runtimeErr)

	code := actionCode
	outErr := ErrRuntimeError
	switch {
	case errors.Is(runtimeErr, ErrRuntimeMissing):
		code = FailureRuntimeMissing
		outErr = ErrContainerUnavailable
	case errors.Is(runtimeErr, ErrRuntimeUnavailable):
		code = FailureRuntimeUnavailable
		outErr = ErrRuntimeUnavailable
	}
	if _, err := conn.Exec(ctx, `UPDATE containers
		SET status = $3, failure_code = $4, updated_at = now()
		WHERE id = $1 AND user_id = $2`, id, userID, StatusFailed, code); err != nil {
		return err
	}
	return outErr
}

func (s *Service) persistMissingContainer(ctx context.Context, conn *pgxpool.Conn, userID, id uuid.UUID) error {
	if _, err := conn.Exec(ctx, `UPDATE containers
		SET status = $3, failure_code = $4, updated_at = now()
		WHERE id = $1 AND user_id = $2`, id, userID, StatusFailed, FailureRuntimeMissing); err != nil {
		return err
	}
	return ErrContainerUnavailable
}

func (s *Service) mutateAndAudit(ctx context.Context, conn *pgxpool.Conn, userID, id uuid.UUID, action, query string, args ...any) error {
	return runTx(ctx, conn, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		actor := userID
		return store.InsertAudit(ctx, tx, store.AuditEntry{
			ActorID: &actor,
			Action:  action,
			Target:  id.String(),
		})
	})
}

// Start starts a stopped deployment and is idempotent when already running.
func (s *Service) Start(ctx context.Context, userID, id uuid.UUID) (Deployment, error) {
	var result Deployment
	err := s.withDeploymentLock(ctx, id, func(lockCtx context.Context, conn *pgxpool.Conn) error {
		opCtx, cancel := context.WithTimeout(context.WithoutCancel(lockCtx), lifecycleTimeout)
		defer cancel()

		d, err := getDeploymentForUser(opCtx, conn, userID, id)
		if err != nil {
			return err
		}
		if d.ContainerID == nil || *d.ContainerID == "" {
			return s.persistMissingContainer(opCtx, conn, userID, id)
		}
		if d.Status == StatusRunning {
			info, err := s.runtime.Inspect(opCtx, *d.ContainerID)
			if err != nil {
				return s.persistFailure(opCtx, conn, userID, id, FailureStartFailed, err)
			}
			if info.Running {
				result = d
				return nil
			}
		}
		if err := s.runtime.Start(opCtx, *d.ContainerID); err != nil {
			return s.persistFailure(opCtx, conn, userID, id, FailureStartFailed, err)
		}
		if err := s.mutateAndAudit(opCtx, conn, userID, id, "container.started", `UPDATE containers
			SET status = $3, started_at = now(), stopped_at = NULL,
				failure_code = NULL, updated_at = now()
			WHERE id = $1 AND user_id = $2`, id, userID, StatusRunning); err != nil {
			return err
		}
		result, err = getDeploymentForUser(opCtx, conn, userID, id)
		return err
	})
	return result, err
}

// Stop stops a deployment and is idempotent when already stopped.
func (s *Service) Stop(ctx context.Context, userID, id uuid.UUID) (Deployment, error) {
	var result Deployment
	err := s.withDeploymentLock(ctx, id, func(lockCtx context.Context, conn *pgxpool.Conn) error {
		opCtx, cancel := context.WithTimeout(context.WithoutCancel(lockCtx), lifecycleTimeout)
		defer cancel()

		d, err := getDeploymentForUser(opCtx, conn, userID, id)
		if err != nil {
			return err
		}
		if d.ContainerID == nil || *d.ContainerID == "" {
			return ErrContainerUnavailable
		}
		if d.Status == StatusStopped {
			info, err := s.runtime.Inspect(opCtx, *d.ContainerID)
			if err != nil {
				return s.persistFailure(opCtx, conn, userID, id, FailureStopFailed, err)
			}
			if !info.Running {
				result = d
				return nil
			}
		}
		if err := s.runtime.Stop(opCtx, *d.ContainerID, 10*time.Second); err != nil {
			return s.persistFailure(opCtx, conn, userID, id, FailureStopFailed, err)
		}
		if err := s.mutateAndAudit(opCtx, conn, userID, id, "container.stopped", `UPDATE containers
			SET status = $3, stopped_at = now(), failure_code = NULL, updated_at = now()
			WHERE id = $1 AND user_id = $2`, id, userID, StatusStopped); err != nil {
			return err
		}
		result, err = getDeploymentForUser(opCtx, conn, userID, id)
		return err
	})
	return result, err
}

// Restart restarts a deployment container.
func (s *Service) Restart(ctx context.Context, userID, id uuid.UUID) (Deployment, error) {
	var result Deployment
	err := s.withDeploymentLock(ctx, id, func(lockCtx context.Context, conn *pgxpool.Conn) error {
		opCtx, cancel := context.WithTimeout(context.WithoutCancel(lockCtx), lifecycleTimeout)
		defer cancel()

		d, err := getDeploymentForUser(opCtx, conn, userID, id)
		if err != nil {
			return err
		}
		if d.ContainerID == nil || *d.ContainerID == "" {
			return s.persistMissingContainer(opCtx, conn, userID, id)
		}
		if err := s.runtime.Restart(opCtx, *d.ContainerID, 10*time.Second); err != nil {
			return s.persistFailure(opCtx, conn, userID, id, FailureRestartFailed, err)
		}
		if err := s.mutateAndAudit(opCtx, conn, userID, id, "container.restarted", `UPDATE containers
			SET status = $3, started_at = now(), stopped_at = NULL,
				failure_code = NULL, updated_at = now()
			WHERE id = $1 AND user_id = $2`, id, userID, StatusRunning); err != nil {
			return err
		}
		result, err = getDeploymentForUser(opCtx, conn, userID, id)
		return err
	})
	return result, err
}

// Delete removes the runtime container and then the deployment row.
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.withDeploymentLock(ctx, id, func(lockCtx context.Context, conn *pgxpool.Conn) error {
		opCtx, cancel := context.WithTimeout(context.WithoutCancel(lockCtx), lifecycleTimeout)
		defer cancel()

		d, err := getDeploymentForUser(opCtx, conn, userID, id)
		if err != nil {
			return err
		}
		if d.ContainerID != nil && *d.ContainerID != "" {
			if err := s.runtime.Remove(opCtx, *d.ContainerID); err != nil {
				slog.Warn("container delete runtime failed",
					"deployment_id", id.String(), "err", err)
				if !errors.Is(err, ErrRuntimeMissing) {
					if errors.Is(err, ErrRuntimeUnavailable) {
						return ErrRuntimeUnavailable
					}
					return ErrRuntimeError
				}
			}
		}
		return runTx(opCtx, conn, func(tx pgx.Tx) error {
			tag, err := tx.Exec(opCtx, `DELETE FROM containers WHERE id = $1 AND user_id = $2`, id, userID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
			actor := userID
			return store.InsertAudit(opCtx, tx, store.AuditEntry{
				ActorID: &actor,
				Action:  "container.deleted",
				Target:  id.String(),
			})
		})
	})
}
