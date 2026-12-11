package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/user"
)

// CreateSession stores a hashed session token.
func CreateSession(ctx context.Context, db DBTX, userID uuid.UUID, tokenHash []byte, expiresAt time.Time, ip, userAgent string) error {
	_, err := db.Exec(ctx, `INSERT INTO sessions (user_id, token_hash, expires_at, ip, user_agent)
		VALUES ($1, $2, $3, NULLIF($4,'')::inet, $5)`, userID, tokenHash, expiresAt, ip, userAgent)
	return err
}

// SessionRow is the join of a session and its user.
type SessionRow struct {
	User      user.User
	ExpiresAt time.Time
}

// GetSessionByHash returns the session and its user when the token is valid and unexpired.
func GetSessionByHash(ctx context.Context, db DBTX, tokenHash []byte) (SessionRow, error) {
	row := db.QueryRow(ctx, `SELECT u.id, u.email, u.name, u.role, u.status, u.image_url,
			u.created_at, u.updated_at, s.expires_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash)

	var out SessionRow
	var role, status string
	err := row.Scan(&out.User.ID, &out.User.Email, &out.User.Name, &role, &status,
		&out.User.ImageURL, &out.User.CreatedAt, &out.User.UpdatedAt, &out.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionRow{}, ErrNotFound
	}
	if err != nil {
		return SessionRow{}, err
	}
	out.User.Role = user.Role(role)
	out.User.Status = user.Status(status)
	return out, nil
}

// DeleteSessionByHash removes one session.
func DeleteSessionByHash(ctx context.Context, db DBTX, tokenHash []byte) error {
	_, err := db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteOtherSessions removes every session for a user except the given hash.
func DeleteOtherSessions(ctx context.Context, db DBTX, userID uuid.UUID, keepHash []byte) error {
	_, err := db.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2`, userID, keepHash)
	return err
}

// DeleteSessionsForUser removes every session for a user.
func DeleteSessionsForUser(ctx context.Context, db DBTX, userID uuid.UUID) error {
	_, err := db.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}
