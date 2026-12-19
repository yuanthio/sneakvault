package entity

import (
	"time"

	"github.com/google/uuid"
)

// Item is a member's saved product.
type Item struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	ProductID uuid.UUID
	CreatedAt time.Time
}

// ListItem is a wishlist row joined with public catalog card fields.
type ListItem struct {
	ProductID    uuid.UUID
	Name         string
	Slug         string
	Brand        string
	MinPrice     int64
	MaxPrice     int64
	TotalStock   int
	PrimaryImage string
	CreatedAt    time.Time
}
