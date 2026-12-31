package entity

import (
	"time"

	"github.com/google/uuid"
)

// Category groups footwear products for browsing and filtering.
type Category struct {
	ID           uuid.UUID
	Name         string
	Slug         string
	Description  string
	IsStorefront bool
	CreatedAt    time.Time
}
