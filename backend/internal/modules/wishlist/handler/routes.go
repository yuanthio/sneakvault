package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts authenticated member wishlist routes.
func RegisterRoutes(
	v1 *gin.RouterGroup,
	wishlistHandler *WishlistHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
	versions middleware.TokenVersionReader,
) {
	group := v1.Group("/wishlist")
	group.Use(middleware.JWTAuth(jwtSecret, blacklist, versions))
	group.Use(middleware.RateLimit(limiter, "wishlist", 60, time.Minute))
	{
		group.GET("", wishlistHandler.List)
		group.POST("", wishlistHandler.Add)
		group.DELETE("/:productId", wishlistHandler.Remove)
	}
}
