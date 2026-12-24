package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts authenticated member notification routes.
func RegisterRoutes(
	v1 *gin.RouterGroup,
	notificationHandler *NotificationHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
	versions middleware.TokenVersionReader,
) {
	group := v1.Group("/notifications")
	group.Use(middleware.JWTAuth(jwtSecret, blacklist, versions))
	// Headroom for light polling of the unread badge.
	group.Use(middleware.RateLimit(limiter, "notifications", 120, time.Minute))
	{
		group.GET("", notificationHandler.List)
		group.GET("/unread-count", notificationHandler.UnreadCount)
		group.PUT("/read-all", notificationHandler.MarkAllRead)
		group.PUT("/:id/read", notificationHandler.MarkRead)
	}
}
