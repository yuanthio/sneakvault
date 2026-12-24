package entity

import (
	"time"

	"github.com/google/uuid"
)

// PasswordResetToken stores only the hash of a one-time reset token.
type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

func (t PasswordResetToken) IsUsed() bool {
	return t.UsedAt != nil
}

func (t PasswordResetToken) IsExpired(now time.Time) bool {
	return !now.Before(t.ExpiresAt)
}
