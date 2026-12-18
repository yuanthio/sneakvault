package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts public Midtrans webhook routes on the v1 group.
func RegisterRoutes(v1 *gin.RouterGroup, paymentHandler *PaymentHandler, limiter redis.RateLimiter) {
	payments := v1.Group("/payments")
	{
		payments.POST(
			"/midtrans/notification",
			middleware.RateLimit(limiter, "midtrans-webhook", 120, time.Minute),
			paymentHandler.MidtransNotification,
		)
	}
}
