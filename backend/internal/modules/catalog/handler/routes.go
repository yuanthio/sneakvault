package handler

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts public catalog routes on the v1 group.
func RegisterRoutes(v1 *gin.RouterGroup, catalogHandler *CatalogHandler) {
	v1.GET("/categories", catalogHandler.ListCategories)
	v1.GET("/products", catalogHandler.ListProducts)
	v1.GET("/products/:slug", catalogHandler.GetProductBySlug)
}
