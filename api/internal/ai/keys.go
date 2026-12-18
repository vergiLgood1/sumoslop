package ai

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/store"
)

// GenerateAPIKey returns a new raw key, its masked hint, and its SHA-256 hash.
func GenerateAPIKey() (raw, hint string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", nil, err
	}
	raw = "sk-" + base64.RawURLEncoding.EncodeToString(b)
	hint = raw[:7] + "..." + raw[len(raw)-4:]
	sum := sha256.Sum256([]byte(raw))
	return raw, hint, sum[:], nil
}

func hashAPIKey(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// ListKeys returns every key owned by the user, newest first.
func (s *Service) ListKeys(ctx context.Context, userID uuid.UUID) ([]APIKey, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+apiKeyColumns+` FROM ai_api_keys
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]APIKey, 0)
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// CreateKey creates a key and returns its raw value once.
func (s *Service) CreateKey(ctx context.Context, userID uuid.UUID, rawName string) (APIKeyWithRaw, error) {
	name, err := ValidateKeyName(rawName)
	if err != nil {
		return APIKeyWithRaw{}, err
	}
	raw, hint, hash, err := GenerateAPIKey()
	if err != nil {
		return APIKeyWithRaw{}, err
	}
	var key APIKey
	err = s.pool.InTx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `INSERT INTO ai_api_keys (user_id, name, key_hash, key_hint)
			VALUES ($1, $2, $3, $4) RETURNING `+apiKeyColumns, userID, name, hash, hint)
		var scanErr error
		key, scanErr = scanAPIKey(row)
		if scanErr != nil {
			return scanErr
		}
		return store.InsertAudit(ctx, tx, store.AuditEntry{
			ActorID: uuidPtr(userID), Action: "ai_key.created", Target: key.ID.String(),
		})
	})
	if err != nil {
		return APIKeyWithRaw{}, err
	}
	return APIKeyWithRaw{APIKey: key, Raw: raw}, nil
}

// RotateKey replaces the hash and hint of an active key and returns the new raw value.
func (s *Service) RotateKey(ctx context.Context, userID, keyID uuid.UUID) (APIKeyWithRaw, error) {
	raw, hint, hash, err := GenerateAPIKey()
	if err != nil {
		return APIKeyWithRaw{}, err
	}
	var out APIKey
	err = s.pool.InTx(ctx, func(tx pgx.Tx) error {
		var revokedAt *string
		err := tx.QueryRow(ctx, `SELECT revoked_at::text FROM ai_api_keys
			WHERE id = $1 AND user_id = $2 FOR UPDATE`, keyID, userID).Scan(&revokedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if revokedAt != nil {
			return ErrKeyRevoked
		}
		row := tx.QueryRow(ctx, `UPDATE ai_api_keys
			SET key_hash = $3, key_hint = $4, last_used_at = NULL, updated_at = now()
			WHERE id = $1 AND user_id = $2 RETURNING `+apiKeyColumns, keyID, userID, hash, hint)
		var scanErr error
		out, scanErr = scanAPIKey(row)
		if scanErr != nil {
			return scanErr
		}
		return store.InsertAudit(ctx, tx, store.AuditEntry{
			ActorID: uuidPtr(userID), Action: "ai_key.rotated", Target: keyID.String(),
		})
	})
	if err != nil {
		return APIKeyWithRaw{}, err
	}
	return APIKeyWithRaw{APIKey: out, Raw: raw}, nil
}

// RevokeKey marks a key revoked. Repeated calls are idempotent.
func (s *Service) RevokeKey(ctx context.Context, userID, keyID uuid.UUID) (APIKey, error) {
	var out APIKey
	err := s.pool.InTx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `UPDATE ai_api_keys
			SET revoked_at = COALESCE(revoked_at, now()), updated_at = now()
			WHERE id = $1 AND user_id = $2 RETURNING `+apiKeyColumns, keyID, userID)
		var scanErr error
		out, scanErr = scanAPIKey(row)
		if scanErr != nil {
			return scanErr
		}
		return store.InsertAudit(ctx, tx, store.AuditEntry{
			ActorID: uuidPtr(userID), Action: "ai_key.revoked", Target: keyID.String(),
		})
	})
	if err != nil {
		return APIKey{}, err
	}
	return out, nil
}

// AuthenticateKey resolves a raw Bearer key to an active key and active user.
func (s *Service) AuthenticateKey(ctx context.Context, raw string) (APIKey, error) {
	if raw == "" {
		return APIKey{}, ErrUnauthorized
	}
	hash := hashAPIKey(raw)
	row := s.pool.QueryRow(ctx, `SELECT k.id, k.user_id, k.name, k.key_hint, k.last_used_at,
			k.revoked_at, k.created_at, k.updated_at
		FROM ai_api_keys k
		JOIN users u ON u.id = k.user_id
		WHERE k.key_hash = $1 AND k.revoked_at IS NULL AND u.status = 'active'`, hash)
	key, err := scanAPIKey(row)
	if errors.Is(err, ErrNotFound) {
		return APIKey{}, ErrUnauthorized
	}
	return key, err
}
