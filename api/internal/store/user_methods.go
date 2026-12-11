package store

import (
	"context"

	"github.com/google/uuid"

	"sumoslop/api/internal/user"
)

// GetUserByID makes Pool satisfy user.Repository.
func (p *Pool) GetUserByID(ctx context.Context, id uuid.UUID) (user.User, error) {
	return GetUserByID(ctx, p, id)
}

// UpdateProfile makes Pool satisfy user.Repository.
func (p *Pool) UpdateProfile(ctx context.Context, id uuid.UUID, name string, imageURL *string) (user.User, error) {
	return UpdateProfile(ctx, p, id, name, imageURL)
}
