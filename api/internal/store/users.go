package store

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/apperr"
	"sumoslop/api/internal/user"
)

// ErrNotFound reports a missing row.
var ErrNotFound = apperr.ErrNotFound

// CreateUserInput carries the values needed to insert an account.
type CreateUserInput struct {
	Email        string
	Name         string
	PasswordHash string
	Role         user.Role
}

func scanUser(row pgx.Row) (user.User, error) {
	var u user.User
	var role, status string
	err := row.Scan(&u.ID, &u.Email, &u.Name, &role, &status, &u.ImageURL, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, ErrNotFound
	}
	if err != nil {
		return user.User{}, err
	}
	u.Role = user.Role(role)
	u.Status = user.Status(status)
	return u, nil
}

const userColumns = `id, email, name, role, status, image_url, created_at, updated_at`

// CreateUser inserts an account and returns it.
func CreateUser(ctx context.Context, db DBTX, in CreateUserInput) (user.User, error) {
	role := in.Role
	if role == "" {
		role = user.RoleUser
	}
	row := db.QueryRow(ctx, `INSERT INTO users (email, name, password_hash, role)
		VALUES ($1, $2, $3, $4) RETURNING `+userColumns,
		strings.ToLower(in.Email), in.Name, in.PasswordHash, string(role))
	return scanUser(row)
}

// GetUserByEmail looks an account up by email, case-insensitively.
func GetUserByEmail(ctx context.Context, db DBTX, email string) (user.User, error) {
	row := db.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, strings.ToLower(email))
	return scanUser(row)
}

// GetUserByID looks an account up by id.
func GetUserByID(ctx context.Context, db DBTX, id uuid.UUID) (user.User, error) {
	row := db.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)
	return scanUser(row)
}

// UpdateProfile changes mutable profile fields.
func UpdateProfile(ctx context.Context, db DBTX, id uuid.UUID, name string, imageURL *string) (user.User, error) {
	row := db.QueryRow(ctx, `UPDATE users SET name = $2, image_url = $3, updated_at = now()
		WHERE id = $1 RETURNING `+userColumns, id, name, imageURL)
	return scanUser(row)
}

// UpdatePassword replaces the stored hash.
func UpdatePassword(ctx context.Context, db DBTX, id uuid.UUID, passwordHash string) error {
	_, err := db.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`, id, passwordHash)
	return err
}

// PasswordHash returns the stored hash for verification.
func PasswordHash(ctx context.Context, db DBTX, id uuid.UUID) (string, error) {
	var hash string
	err := db.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, id).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}

// UpdateRoleStatus changes authorization fields for an account.
func UpdateRoleStatus(ctx context.Context, db DBTX, id uuid.UUID, role *user.Role, status *user.Status) (user.User, error) {
	row := db.QueryRow(ctx, `UPDATE users SET
			role = COALESCE($2, role),
			status = COALESCE($3, status),
			updated_at = now()
		WHERE id = $1 RETURNING `+userColumns, id, nullableString(role), nullableStatus(status))
	return scanUser(row)
}

func nullableString(r *user.Role) any {
	if r == nil {
		return nil
	}
	return string(*r)
}

func nullableStatus(s *user.Status) any {
	if s == nil {
		return nil
	}
	return string(*s)
}

// ListUsersParams filters the admin user list.
type ListUsersParams struct {
	Page   int
	Limit  int
	Roles  []string
	Search string
	Sort   string
}

// ListUsers returns a page of accounts and the total matching count.
func ListUsers(ctx context.Context, db DBTX, p ListUsersParams) ([]user.User, int, error) {
	args := []any{}
	where := []string{"1=1"}
	if len(p.Roles) > 0 {
		args = append(args, p.Roles)
		where = append(where, "role::text = ANY($"+itoa(len(args))+")")
	}
	if p.Search != "" {
		args = append(args, "%"+strings.ToLower(p.Search)+"%")
		where = append(where, "(name ILIKE $"+itoa(len(args))+" OR email::text ILIKE $"+itoa(len(args))+")")
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM users WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := "created_at DESC"
	switch p.Sort {
	case "name":
		order = "name ASC"
	case "-name":
		order = "name DESC"
	case "created_at":
		order = "created_at ASC"
	}

	args = append(args, p.Limit, (p.Page-1)*p.Limit)
	rows, err := db.Query(ctx, `SELECT `+userColumns+` FROM users WHERE `+clause+
		` ORDER BY `+order+` LIMIT $`+itoa(len(args)-1)+` OFFSET $`+itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]user.User, 0, p.Limit)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

// CountAdmins reports how many active admins exist, used to protect the last one.
func CountAdmins(ctx context.Context, db DBTX) (int, error) {
	var n int
	err := db.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'admin'`).Scan(&n)
	return n, err
}

// CreateWalletForUser inserts an empty wallet row.
func CreateWalletForUser(ctx context.Context, db DBTX, id uuid.UUID) error {
	_, err := db.Exec(ctx, `INSERT INTO wallets (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, id)
	return err
}
