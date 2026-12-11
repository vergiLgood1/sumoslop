package user

import (
	"time"

	"github.com/google/uuid"
)

// Role is the authorization level of a user.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// Status controls whether a user may authenticate.
type Status string

const (
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
)

// User is the public representation of an account.
type User struct {
	ID        uuid.UUID
	Email     string
	Name      string
	Role      Role
	Status    Status
	ImageURL  *string
	CreatedAt time.Time
	UpdatedAt time.Time
}
