package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts member auth and address routes on the v1 group.
func RegisterRoutes(
	v1 *gin.RouterGroup,
	authHandler *AuthHandler,
	addressHandler *AddressHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
) {
	auth := v1.Group("/auth")
	{
		auth.POST(
			"/register",
			middleware.RateLimit(limiter, "auth-register", 10, time.Minute),
			authHandler.Register,
		)
		auth.POST(
			"/login",
			middleware.RateLimit(limiter, "auth-login", 20, time.Minute),
			authHandler.Login,
		)
		auth.POST(
			"/logout",
			middleware.JWTAuth(jwtSecret, blacklist),
			authHandler.Logout,
		)
		auth.POST(
			"/refresh",
			middleware.RateLimit(limiter, "auth-refresh", 20, time.Minute),
			authHandler.Refresh,
		)
	}

	me := v1.Group("/me")
	me.Use(middleware.JWTAuth(jwtSecret, blacklist))
	{
		me.GET("", authHandler.GetMe)
		me.PUT("", authHandler.UpdateMe)
		me.PUT("/password", authHandler.ChangePassword)
	}

	addresses := v1.Group("/addresses")
	addresses.Use(middleware.JWTAuth(jwtSecret, blacklist))
	{
		addresses.GET("", addressHandler.List)
		addresses.POST("", addressHandler.Create)
		addresses.PUT("/:id", addressHandler.Update)
		addresses.DELETE("/:id", addressHandler.Delete)
		addresses.PUT("/:id/default", addressHandler.SetDefault)
	}
}
