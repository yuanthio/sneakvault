package handler

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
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

// ListBrands godoc
// @Summary List brand filter options
// @Description Brands of active products in storefront categories, sorted by name (at most 200). Spellings that differ only by case are merged. Pass name as the brand filter on GET /products.
// @Tags catalog
// @Produce json
// @Success 200 {object} response.Body{data=[]dto.BrandResponse}
// @Failure 429 {object} map[string]interface{}
// @Router /brands [get]
func (h *CatalogHandler) ListBrands(c *gin.Context) {
	items, err := h.catalog.ListBrands(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// parseBrandParam rejects malformed query strings and repeated values, which
// c.Query would silently drop and so return an unfiltered catalog.
func parseBrandParam(rawQuery string) (string, error) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", apperrors.Validation("malformed query string")
	}
	brands := values["brand"]
	switch len(brands) {
	case 0:
		return "", nil
	case 1:
		return brands[0], nil
	default:
		return "", apperrors.Validation("brand must be provided at most once")
	}
}

// ListProducts godoc
// @Summary List catalog products with filters
// @Description Only active products in storefront categories are listed and counted. Filters are combined with AND. Each product includes description, the current primary image, total_stock, available_size_count (sizes with stock > 0), and low_stock_size_count (sizes with stock 1-3).
// @Tags catalog
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param q query string false "Search name, brand, description, or SKU (max 100 characters)" maxlength(100)
// @Param category query string false "Category slug or UUID"
// @Param brand query string false "Exact brand name, case-insensitive (single value, max 100 characters)" maxlength(100)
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

	brand, err := parseBrandParam(c.Request.URL.RawQuery)
	if err != nil {
		response.Fail(c, err)
		return
	}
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
		Brand:    brand,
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
