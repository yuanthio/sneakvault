package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts authenticated checkout routes on the v1 group.
func RegisterRoutes(
	v1 *gin.RouterGroup,
	orderHandler *OrderHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
) {
	checkout := v1.Group("")
	checkout.Use(middleware.JWTAuth(jwtSecret, blacklist))
	{
		checkout.POST(
			"/checkout",
			middleware.RateLimit(limiter, "checkout", 20, time.Minute),
			orderHandler.Checkout,
		)
	}
}
