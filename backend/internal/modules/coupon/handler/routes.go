package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterAdminRoutes mounts coupon management behind JWT and RequireAdmin.
func RegisterAdminRoutes(
	v1 *gin.RouterGroup,
	couponHandler *CouponHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
	versions middleware.TokenVersionReader,
) {
	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuth(jwtSecret, blacklist, versions), middleware.RequireAdmin())
	{
		admin.GET(
			"/coupons",
			middleware.RateLimit(limiter, "admin-coupons", 60, time.Minute),
			couponHandler.List,
		)
		admin.POST(
			"/coupons",
			middleware.RateLimit(limiter, "admin-coupons-write", 30, time.Minute),
			couponHandler.Create,
		)
		admin.PUT(
			"/coupons/:id",
			middleware.RateLimit(limiter, "admin-coupons-write", 30, time.Minute),
			couponHandler.Update,
		)
	}
}
