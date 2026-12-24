package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleMember = "member"
	RoleAdmin  = "admin"
)

// User is the authenticated account domain model.
type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	Role         string
	TokenVersion int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u User) IsMember() bool {
	return u.Role == RoleMember
}
