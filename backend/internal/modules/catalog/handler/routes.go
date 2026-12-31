package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

// RegisterRoutes mounts public catalog routes on the v1 group.
func RegisterRoutes(v1 *gin.RouterGroup, catalogHandler *CatalogHandler, limiter redis.RateLimiter) {
	v1.GET("/categories", catalogHandler.ListCategories)
	// Server-side rendering shares one IP across visitors, so the limit is generous.
	v1.GET("/brands", middleware.RateLimit(limiter, "catalog-brands", 300, time.Minute), catalogHandler.ListBrands)
	v1.GET("/products", catalogHandler.ListProducts)
	v1.GET("/products/:slug", catalogHandler.GetProductBySlug)
}

// RegisterAdminRoutes mounts admin catalog management behind JWT + admin role.
func RegisterAdminRoutes(
	v1 *gin.RouterGroup,
	adminHandler *AdminCatalogHandler,
	limiter redis.RateLimiter,
	jwtSecret string,
	blacklist redis.TokenBlacklist,
	versions middleware.TokenVersionReader,
) {
	admin := v1.Group("/admin")
	admin.Use(middleware.JWTAuth(jwtSecret, blacklist, versions), middleware.RequireAdmin())
	admin.Use(middleware.RateLimit(limiter, "admin-catalog", 60, time.Minute))
	{
		admin.GET("/categories", adminHandler.ListCategories)
		admin.POST("/categories", adminHandler.CreateCategory)
		admin.PUT("/categories/:id", adminHandler.UpdateCategory)
		admin.DELETE("/categories/:id", adminHandler.DeleteCategory)

		admin.GET("/products", adminHandler.ListProducts)
		admin.POST("/products", adminHandler.CreateProduct)
		admin.GET("/products/:id", adminHandler.GetProduct)
		admin.PUT("/products/:id", adminHandler.UpdateProduct)
		admin.DELETE("/products/:id", adminHandler.DeactivateProduct)
		admin.POST("/products/:id/variants", adminHandler.CreateVariant)
		admin.PUT("/variants/:variantId", adminHandler.UpdateVariant)
		admin.POST("/products/:id/images", adminHandler.UploadImage)
		admin.PUT("/products/:id/images/:imageId/primary", adminHandler.SetPrimaryImage)
		admin.DELETE("/products/:id/images/:imageId", adminHandler.DeleteImage)
	}
}
