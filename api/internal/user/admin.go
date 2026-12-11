package user

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"sumoslop/api/internal/apperr"
	"sumoslop/api/internal/httpx"
)

// ListParams filters the admin user list.
type ListParams struct {
	Page   int
	Limit  int
	Roles  []string
	Search string
	Sort   string
}

// Page is one page of accounts plus the total matching count.
type Page struct {
	Items []User
	Total int
}

// AdminUpdate describes a role and/or status change requested by an admin.
type AdminUpdate struct {
	ActorID  uuid.UUID
	TargetID uuid.UUID
	Role     *Role
	Status   *Status
}

// List returns a filtered page of accounts.
func (s *Service) List(ctx context.Context, p ListParams) (Page, error) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 10
	}
	if p.Limit > 100 {
		p.Limit = 100
	}

	rows, total, err := s.repo.List(ctx, p)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: rows, Total: total}, nil
}

// UpdateAdmin changes role and/or status for another account. It refuses to let an admin
// lock themselves out and refuses to demote the last remaining admin.
func (s *Service) UpdateAdmin(ctx context.Context, actorID, targetID uuid.UUID, role *Role, status *Status) (User, error) {
	if role != nil && *role != RoleUser && *role != RoleAdmin {
		return User{}, httpx.Validation(map[string]string{"role": "nilai role tidak dikenal"})
	}
	if status != nil && *status != StatusActive && *status != StatusSuspended {
		return User{}, httpx.Validation(map[string]string{"status": "nilai status tidak dikenal"})
	}
	if status != nil && *status == StatusSuspended && actorID == targetID {
		return User{}, httpx.Conflict("tidak bisa menonaktifkan akun sendiri")
	}

	updated, err := s.repo.ApplyAdminUpdate(ctx, AdminUpdate{
		ActorID: actorID, TargetID: targetID, Role: role, Status: status,
	})
	switch {
	case errors.Is(err, apperr.ErrLastAdmin):
		return User{}, httpx.Conflict("tidak bisa menurunkan admin terakhir")
	case errors.Is(err, apperr.ErrNotFound):
		return User{}, httpx.NotFound()
	case err != nil:
		return User{}, err
	}
	return updated, nil
}
