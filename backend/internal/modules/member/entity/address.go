package entity

import (
	"time"

	"github.com/google/uuid"
)

// Address is a member shipping destination.
type Address struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	RecipientName string
	Phone         string
	StreetAddress string
	City          string
	PostalCode    string
	IsDefault     bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// BelongsTo reports whether the address is owned by userID.
func (a Address) BelongsTo(userID uuid.UUID) bool {
	return a.UserID == userID
}
