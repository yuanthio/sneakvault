package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts authenticated checkout and order history routes.
func RegisterRoutes(
	v1 *gin.RouterGroup,
	orderHandler *OrderHandler,
	shippingHandler *ShippingHandler,
	returnHandler *ReturnHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
	versions middleware.TokenVersionReader,
) {
	secured := v1.Group("")
	secured.Use(middleware.JWTAuth(jwtSecret, blacklist, versions))
	{
		secured.POST(
			"/checkout",
			middleware.RateLimit(limiter, "checkout", 20, time.Minute),
			orderHandler.Checkout,
		)
		secured.POST(
			"/checkout/quote",
			middleware.RateLimit(limiter, "checkout-quote", 30, time.Minute),
			shippingHandler.Quote,
		)
		secured.GET(
			"/orders",
			middleware.RateLimit(limiter, "orders-list", 60, time.Minute),
			orderHandler.List,
		)
		secured.GET(
			"/orders/:order_number",
			middleware.RateLimit(limiter, "orders-detail", 60, time.Minute),
			orderHandler.Get,
		)
		secured.POST(
			"/orders/:order_number/cancel",
			middleware.RateLimit(limiter, "orders-cancel", 20, time.Minute),
			orderHandler.Cancel,
		)
		secured.POST(
			"/orders/:order_number/returns",
			middleware.RateLimit(limiter, "orders-returns-create", 20, time.Minute),
			returnHandler.Create,
		)
		secured.GET(
			"/orders/:order_number/returns",
			middleware.RateLimit(limiter, "orders-returns-list", 60, time.Minute),
			returnHandler.ListMine,
		)
	}

	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuth(jwtSecret, blacklist, versions), middleware.RequireAdmin())
	{
		admin.GET(
			"/dashboard",
			middleware.RateLimit(limiter, "admin-dashboard", 60, time.Minute),
			orderHandler.Dashboard,
		)
		admin.GET(
			"/reports",
			middleware.RateLimit(limiter, "admin-reports", 60, time.Minute),
			orderHandler.Report,
		)
		admin.GET(
			"/orders",
			middleware.RateLimit(limiter, "admin-orders", 60, time.Minute),
			orderHandler.ListAllAdmin,
		)
		admin.GET(
			"/orders/:order_number",
			middleware.RateLimit(limiter, "admin-orders-detail", 60, time.Minute),
			orderHandler.GetAdmin,
		)
		admin.PUT(
			"/orders/:order_number/fulfillment",
			middleware.RateLimit(limiter, "admin-orders-fulfillment", 30, time.Minute),
			orderHandler.UpdateFulfillment,
		)
		admin.GET(
			"/returns",
			middleware.RateLimit(limiter, "admin-returns", 60, time.Minute),
			returnHandler.ListAdmin,
		)
		admin.PUT(
			"/returns/:id",
			middleware.RateLimit(limiter, "admin-returns-write", 30, time.Minute),
			returnHandler.Decide,
		)
		admin.POST(
			"/returns/:id/receive",
			middleware.RateLimit(limiter, "admin-returns-write", 30, time.Minute),
			returnHandler.Receive,
		)
		admin.POST(
			"/returns/:id/refund/retry",
			middleware.RateLimit(limiter, "admin-returns-refund", 20, time.Minute),
			returnHandler.RetryRefund,
		)
		admin.POST(
			"/returns/:id/refund/manual",
			middleware.RateLimit(limiter, "admin-returns-refund", 20, time.Minute),
			returnHandler.ManualRefund,
		)
		admin.GET(
			"/shipping-rates",
			middleware.RateLimit(limiter, "admin-shipping-rates", 60, time.Minute),
			shippingHandler.ListRates,
		)
		admin.POST(
			"/shipping-rates",
			middleware.RateLimit(limiter, "admin-shipping-rates-write", 30, time.Minute),
			shippingHandler.CreateRate,
		)
		admin.PUT(
			"/shipping-rates/:id",
			middleware.RateLimit(limiter, "admin-shipping-rates-write", 30, time.Minute),
			shippingHandler.UpdateRate,
		)
		admin.DELETE(
			"/shipping-rates/:id",
			middleware.RateLimit(limiter, "admin-shipping-rates-write", 30, time.Minute),
			shippingHandler.DeleteRate,
		)
	}
}
