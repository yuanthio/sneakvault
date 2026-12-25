package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts public, member, and admin review routes.
func RegisterRoutes(
	v1 *gin.RouterGroup,
	reviewHandler *ReviewHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
	versions middleware.TokenVersionReader,
) {
	v1.GET(
		"/products/:slug/reviews",
		middleware.RateLimit(limiter, "product-reviews", 120, time.Minute),
		reviewHandler.ListPublic,
	)

	member := v1.Group("/reviews")
	member.Use(middleware.JWTAuth(jwtSecret, blacklist, versions))
	member.Use(middleware.RateLimit(limiter, "reviews", 30, time.Minute))
	{
		member.GET("", reviewHandler.ListMine)
		member.POST("", reviewHandler.Create)
		member.GET("/:id", reviewHandler.GetMine)
		member.PUT("/:id", reviewHandler.Update)
		member.DELETE("/:id", reviewHandler.Delete)
	}

	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuth(jwtSecret, blacklist, versions), middleware.RequireAdmin())
	admin.Use(middleware.RateLimit(limiter, "admin-reviews", 60, time.Minute))
	{
		admin.GET("/reviews", reviewHandler.ListAdmin)
		admin.PUT("/reviews/:id/visibility", reviewHandler.SetVisibility)
	}
}
