package container

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sumoslop/api/internal/store"
)

const (
	defaultMaxPerUser    = 3
	createRuntimeTimeout = 2 * time.Minute
	cleanupTimeout       = 10 * time.Second
)

// Service implements the container catalog and deployment lifecycle.
type Service struct {
	pool       *store.Pool
	runtime    Runtime
	maxPerUser int
}

// NewService builds the container domain service.
func NewService(pool *store.Pool, runtime Runtime, maxPerUser int) *Service {
	if runtime == nil {
		runtime = UnavailableRuntime{}
	}
	if maxPerUser <= 0 {
		maxPerUser = defaultMaxPerUser
	}
	return &Service{pool: pool, runtime: runtime, maxPerUser: maxPerUser}
}

// ListTemplates returns active allowlisted templates.
func (s *Service) ListTemplates(ctx context.Context) ([]Template, error) {
	templates, err := listTemplates(ctx, s.pool)
	if err != nil {
		return nil, err
	}
	if templates == nil {
		templates = []Template{}
	}
	return templates, nil
}

// Create provisions a deployment row and a real container from an allowlisted template.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (Deployment, error) {
	tpl, err := getActiveTemplate(ctx, s.pool, in.TemplateID)
	if errors.Is(err, ErrTemplateNotFound) {
		return Deployment{}, &ValidationError{Fields: map[string]string{
			"template_id": "template tidak ditemukan atau tidak aktif",
		}}
	}
	if err != nil {
		return Deployment{}, err
	}
	params, err := ValidateCreate(in, tpl)
	if err != nil {
		return Deployment{}, err
	}

	id := uuid.New()
	err = s.pool.InTx(ctx, func(tx pgx.Tx) error {
		var locked uuid.UUID
		if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&locked); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM containers WHERE user_id = $1`, userID).Scan(&count); err != nil {
			return err
		}
		if count >= s.maxPerUser {
			return ErrLimitReached
		}
		if _, err := tx.Exec(ctx, `INSERT INTO containers
			(id, user_id, template_id, name, status, cpu_millis, memory_mb, container_port)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			id, userID, tpl.ID, params.Name, StatusCreating, params.CPUMillis, params.MemoryMB, tpl.ContainerPort); err != nil {
			if isUniqueViolation(err) {
				return ErrNameTaken
			}
			return err
		}
		return nil
	})
	if err != nil {
		return Deployment{}, err
	}

	var result Deployment
	lockErr := s.withDeploymentLock(ctx, id, func(lockCtx context.Context, conn *pgxpool.Conn) error {
		opCtx, cancel := context.WithTimeout(context.WithoutCancel(lockCtx), createRuntimeTimeout)
		defer cancel()

		// A concurrent Delete may have won the lock between insert and here.
		if _, err := getDeploymentForUser(opCtx, conn, userID, id); err != nil {
			return err
		}

		cleanupContainer := func(containerID string) {
			if containerID == "" {
				return
			}
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), cleanupTimeout)
			defer cleanupCancel()
			if err := s.runtime.Remove(cleanupCtx, containerID); err != nil && !errors.Is(err, ErrRuntimeMissing) {
				slog.Warn("container create cleanup failed", "deployment_id", id.String(), "err", err)
			}
		}
		cleanupRow := func() {
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), cleanupTimeout)
			defer cleanupCancel()
			if _, err := conn.Exec(cleanupCtx, `DELETE FROM containers WHERE id = $1`, id); err != nil {
				slog.Warn("container create row cleanup failed", "deployment_id", id.String(), "err", err)
			}
		}
		runtimeFailed := func(containerID string, runtimeErr error) error {
			slog.Warn("container create runtime failed", "deployment_id", id.String(), "err", runtimeErr)
			cleanupContainer(containerID)
			cleanupRow()
			if errors.Is(runtimeErr, ErrRuntimeUnavailable) {
				return ErrRuntimeUnavailable
			}
			return ErrRuntimeError
		}

		if err := s.runtime.EnsureImage(opCtx, tpl.Image); err != nil {
			return runtimeFailed("", err)
		}
		containerID, err := s.runtime.Create(opCtx, CreateSpec{
			Name:          containerName(id),
			Image:         tpl.Image,
			Command:       tpl.Command,
			CPUMillis:     params.CPUMillis,
			MemoryMB:      params.MemoryMB,
			ContainerPort: tpl.ContainerPort,
			DeploymentID:  id,
			UserID:        userID,
		})
		if err != nil {
			return runtimeFailed("", err)
		}
		// Persist the runtime ID before starting so a crash or delete can still find it.
		tag, err := conn.Exec(opCtx, `UPDATE containers
			SET container_id = $2, updated_at = now()
			WHERE id = $1 AND user_id = $3`, id, containerID, userID)
		if err != nil {
			cleanupContainer(containerID)
			cleanupRow()
			return err
		}
		if tag.RowsAffected() == 0 {
			cleanupContainer(containerID)
			return ErrNotFound
		}
		if err := s.runtime.Start(opCtx, containerID); err != nil {
			return runtimeFailed(containerID, err)
		}
		info, err := s.runtime.Inspect(opCtx, containerID)
		if err != nil {
			return runtimeFailed(containerID, err)
		}
		var hostPort *int
		if info.HostPort > 0 {
			hp := info.HostPort
			hostPort = &hp
		}

		dbCtx, dbCancel := context.WithTimeout(context.WithoutCancel(lockCtx), 15*time.Second)
		defer dbCancel()
		err = runTx(dbCtx, conn, func(tx pgx.Tx) error {
			tag, err := tx.Exec(dbCtx, `UPDATE containers
				SET status = $3, host_port = $4,
					started_at = now(), stopped_at = NULL, failure_code = NULL, updated_at = now()
				WHERE id = $1 AND user_id = $2`, id, userID, StatusRunning, hostPort)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return ErrNotFound
			}
			actor := userID
			return store.InsertAudit(dbCtx, tx, store.AuditEntry{
				ActorID: &actor,
				Action:  "container.created",
				Target:  id.String(),
			})
		})
		if err != nil {
			cleanupContainer(containerID)
			return err
		}
		result, err = getDeploymentForUser(dbCtx, conn, userID, id)
		return err
	})
	if lockErr != nil {
		return Deployment{}, lockErr
	}
	return result, nil
}
