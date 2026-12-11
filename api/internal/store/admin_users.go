package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"sumoslop/api/internal/apperr"
	"sumoslop/api/internal/user"
)

// ErrLastAdmin reports an attempt to demote the only remaining admin.
var ErrLastAdmin = apperr.ErrLastAdmin

// List adapts ListUsers to user.Repository.
func (p *Pool) List(ctx context.Context, params user.ListParams) ([]user.User, int, error) {
	return ListUsers(ctx, p, ListUsersParams{
		Page: params.Page, Limit: params.Limit,
		Roles: params.Roles, Search: params.Search, Sort: params.Sort,
	})
}

// ApplyAdminUpdate changes role/status, drops sessions on suspension, and writes an audit
// entry — all in one transaction.
func (p *Pool) ApplyAdminUpdate(ctx context.Context, in user.AdminUpdate) (user.User, error) {
	var updated user.User
	err := p.InTx(ctx, func(tx pgx.Tx) error {
		current, err := GetUserByID(ctx, tx, in.TargetID)
		if err != nil {
			return err
		}

		if in.Role != nil && *in.Role == user.RoleUser && current.Role == user.RoleAdmin {
			admins, err := CountAdmins(ctx, tx)
			if err != nil {
				return err
			}
			if admins <= 1 {
				return ErrLastAdmin
			}
		}

		next, err := UpdateRoleStatus(ctx, tx, in.TargetID, in.Role, in.Status)
		if err != nil {
			return err
		}
		updated = next

		if in.Status != nil && *in.Status == user.StatusSuspended {
			if err := DeleteSessionsForUser(ctx, tx, in.TargetID); err != nil {
				return err
			}
		}

		entry := AuditEntry{ActorID: &in.ActorID, Target: in.TargetID.String()}
		switch {
		case in.Role != nil && *in.Role != current.Role:
			entry.Action = "user.role_changed"
			entry.Meta = map[string]any{"from": string(current.Role), "to": string(*in.Role)}
		case in.Status != nil && *in.Status == user.StatusSuspended:
			entry.Action = "user.suspended"
		case in.Status != nil && *in.Status == user.StatusActive && current.Status == user.StatusSuspended:
			entry.Action = "user.activated"
		}
		if entry.Action != "" {
			if err := InsertAudit(ctx, tx, entry); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return user.User{}, err
	}
	return updated, nil
}
