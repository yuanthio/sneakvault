package dto

import (
	"time"

	"github.com/yuanthio/sneakvault/backend/internal/modules/notification/entity"
)

// NotificationResponse is one in-app notification owned by the member.
type NotificationResponse struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	OrderNumber string     `json:"order_number,omitempty"`
	IsRead      bool       `json:"is_read"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// UnreadCountResponse is the number of unread notifications for the member.
type UnreadCountResponse struct {
	UnreadCount int64 `json:"unread_count"`
}

// MarkAllReadResponse reports how many notifications were marked as read.
type MarkAllReadResponse struct {
	Updated int64 `json:"updated"`
}

func ToNotificationResponse(n entity.Notification) NotificationResponse {
	return NotificationResponse{
		ID:          n.ID.String(),
		Type:        string(n.Type),
		Title:       n.Title,
		Body:        n.Body,
		OrderNumber: n.OrderNumber,
		IsRead:      n.IsRead(),
		ReadAt:      n.ReadAt,
		CreatedAt:   n.CreatedAt,
	}
}
