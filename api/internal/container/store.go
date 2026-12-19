package container

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"sumoslop/api/internal/store"
)

const templateColumns = `id, display_name, description, image, container_port, command,
	default_cpu_millis, default_memory_mb, is_active`

func scanTemplate(row pgx.Row) (Template, error) {
	var tpl Template
	var rawCommand []byte
	err := row.Scan(
		&tpl.ID, &tpl.DisplayName, &tpl.Description, &tpl.Image, &tpl.ContainerPort,
		&rawCommand, &tpl.DefaultCPUMillis, &tpl.DefaultMemoryMB, &tpl.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Template{}, ErrTemplateNotFound
	}
	if err != nil {
		return Template{}, err
	}
	if len(rawCommand) > 0 {
		if err := json.Unmarshal(rawCommand, &tpl.Command); err != nil {
			return Template{}, err
		}
	}
	if tpl.Command == nil {
		tpl.Command = []string{}
	}
	return tpl, nil
}

func listTemplates(ctx context.Context, db store.DBTX) ([]Template, error) {
	rows, err := db.Query(ctx, `SELECT `+templateColumns+`
		FROM container_templates WHERE is_active ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Template, 0)
	for rows.Next() {
		tpl, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, tpl)
	}
	return out, rows.Err()
}

func getActiveTemplate(ctx context.Context, db store.DBTX, id string) (Template, error) {
	return scanTemplate(db.QueryRow(ctx, `SELECT `+templateColumns+`
		FROM container_templates WHERE id = $1 AND is_active`, id))
}

const deploymentColumns = `c.id, c.user_id, c.template_id, t.display_name, t.image,
	c.name, c.container_id, c.status, c.failure_code, c.cpu_millis, c.memory_mb,
	c.container_port, c.host_port, c.created_at, c.updated_at, c.started_at, c.stopped_at`

const deploymentFrom = ` FROM containers c JOIN container_templates t ON t.id = c.template_id`

func scanDeployment(row pgx.Row) (Deployment, error) {
	var d Deployment
	err := row.Scan(
		&d.ID, &d.UserID, &d.TemplateID, &d.TemplateDisplayName, &d.Image,
		&d.Name, &d.ContainerID, &d.Status, &d.FailureCode, &d.CPUMillis, &d.MemoryMB,
		&d.ContainerPort, &d.HostPort, &d.CreatedAt, &d.UpdatedAt, &d.StartedAt, &d.StoppedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Deployment{}, ErrNotFound
	}
	return d, err
}

func getDeploymentForUser(ctx context.Context, db store.DBTX, userID, id uuid.UUID) (Deployment, error) {
	return scanDeployment(db.QueryRow(ctx, `SELECT `+deploymentColumns+deploymentFrom+`
		WHERE c.id = $1 AND c.user_id = $2`, id, userID))
}

func listDeployments(ctx context.Context, db store.DBTX, userID uuid.UUID) ([]Deployment, error) {
	rows, err := db.Query(ctx, `SELECT `+deploymentColumns+deploymentFrom+`
		WHERE c.user_id = $1 ORDER BY c.created_at DESC, c.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Deployment, 0)
	for rows.Next() {
		d, err := scanDeployment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
