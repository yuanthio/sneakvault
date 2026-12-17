package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// RateLimit applies a Redis fixed-window limiter keyed by client IP + route group.
func RateLimit(limiter redis.RateLimiter, group string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("ratelimit:%s:%s", group, c.ClientIP())
		allowed, err := limiter.Allow(c.Request.Context(), key, limit, window)
		if err != nil {
			response.FailMessage(c, 500, "internal", "rate limiter unavailable")
			c.Abort()
			return
		}
		if !allowed {
			response.FailMessage(c, 429, "rate_limited", "too many requests, try again later")
			c.Abort()
			return
		}
		c.Next()
	}
}
