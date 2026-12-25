package entity

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	MinRating     = 1
	MaxRating     = 5
	MaxCommentLen = 500
)

// Review is one member rating for a purchased product.
type Review struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	ProductID   uuid.UUID
	OrderID     uuid.UUID
	Rating      int
	Comment     string
	IsHidden    bool
	MemberName  string
	ProductName string
	ProductSlug string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// BelongsTo reports whether the review is owned by userID.
func (r Review) BelongsTo(userID uuid.UUID) bool {
	return r.UserID == userID
}

// NormalizeComment trims a review comment and keeps it optional.
func NormalizeComment(comment string) string {
	return strings.TrimSpace(comment)
}

// ValidRating reports whether rating is an integer from 1 to 5.
func ValidRating(rating int) bool {
	return rating >= MinRating && rating <= MaxRating
}

// ValidComment reports whether the trimmed comment fits the 500-character limit.
func ValidComment(comment string) bool {
	return utf8.RuneCountInString(NormalizeComment(comment)) <= MaxCommentLen
}
