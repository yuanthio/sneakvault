package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// CatalogHandler exposes public catalog HTTP endpoints.
type CatalogHandler struct {
	catalog *service.CatalogService
}

func NewCatalogHandler(catalog *service.CatalogService) *CatalogHandler {
	return &CatalogHandler{catalog: catalog}
}

// ListCategories godoc
// @Summary List footwear categories
// @Description Only storefront categories are returned.
// @Tags catalog
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /categories [get]
func (h *CatalogHandler) ListCategories(c *gin.Context) {
	items, err := h.catalog.ListCategories(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// ListProducts godoc
// @Summary List catalog products with filters
// @Description Only active products in storefront categories are listed and counted. Each product includes description, the current primary image, total_stock, available_size_count (sizes with stock > 0), and low_stock_size_count (sizes with stock 1-3).
// @Tags catalog
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param q query string false "Search name or brand (max 100 characters)"
// @Param category query string false "Category slug or UUID"
// @Param size query string false "Shoe size filter"
// @Param min_price query int false "Minimum effective price"
// @Param max_price query int false "Maximum effective price"
// @Param in_stock query bool false "Only products with stock"
// @Param sort query string false "newest|price_asc|price_desc"
// @Success 200 {object} response.Body{data=[]dto.ProductListItemResponse}
// @Failure 400 {object} map[string]interface{}
// @Router /products [get]
func (h *CatalogHandler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	minPrice, err := service.ParseOptionalInt64(c.Query("min_price"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	maxPrice, err := service.ParseOptionalInt64(c.Query("max_price"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	inStock, err := service.ParseOptionalBool(c.Query("in_stock"))
	if err != nil {
		response.Fail(c, err)
		return
	}

	query := dto.ListProductsQuery{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("q"),
		Category: c.Query("category"),
		Size:     c.Query("size"),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		InStock:  inStock,
		Sort:     c.DefaultQuery("sort", "newest"),
	}

	items, meta, err := h.catalog.ListProducts(c.Request.Context(), query)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// GetProductBySlug godoc
// @Summary Get product detail by slug
// @Description Returns 404 for inactive products and products in hidden categories.
// @Tags catalog
// @Produce json
// @Param slug path string true "Product slug"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /products/{slug} [get]
func (h *CatalogHandler) GetProductBySlug(c *gin.Context) {
	item, err := h.catalog.GetProductBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}
