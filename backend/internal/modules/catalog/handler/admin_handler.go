package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/service"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// AdminCatalogHandler exposes admin-only catalog management endpoints.
type AdminCatalogHandler struct {
	admin *service.AdminCatalogService
}

func NewAdminCatalogHandler(admin *service.AdminCatalogService) *AdminCatalogHandler {
	return &AdminCatalogHandler{admin: admin}
}

// ListCategories godoc
// @Summary List all footwear categories
// @Description Includes categories hidden from the storefront. Each category carries is_storefront.
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.Body{data=[]dto.AdminCategoryResponse}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/categories [get]
func (h *AdminCatalogHandler) ListCategories(c *gin.Context) {
	items, err := h.admin.ListCategories(c.Request.Context())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, items)
}

// CreateCategory godoc
// @Summary Create a footwear category
// @Description is_storefront is optional and defaults to true.
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.UpsertCategoryRequest true "Category payload"
// @Success 201 {object} response.Body{data=dto.AdminCategoryResponse}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/categories [post]
func (h *AdminCatalogHandler) CreateCategory(c *gin.Context) {
	var req dto.UpsertCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid category payload")
		return
	}
	item, err := h.admin.CreateCategory(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// UpdateCategory godoc
// @Summary Update a footwear category
// @Description is_storefront is optional and keeps its stored value when omitted. Changing it invalidates the catalog cache.
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Category ID"
// @Param body body dto.UpsertCategoryRequest true "Category payload"
// @Success 200 {object} response.Body{data=dto.AdminCategoryResponse}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/categories/{id} [put]
func (h *AdminCatalogHandler) UpdateCategory(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpsertCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid category payload")
		return
	}
	item, err := h.admin.UpdateCategory(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// DeleteCategory godoc
// @Summary Delete a category that has no products
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /admin/categories/{id} [delete]
func (h *AdminCatalogHandler) DeleteCategory(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.admin.DeleteCategory(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ListProducts godoc
// @Summary List admin products including inactive
// @Description Includes products in hidden categories. Each product includes description, primary image, active flag, total_stock, available_size_count, and low_stock_size_count.
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param q query string false "Search name or brand (max 100 characters)"
// @Param category query string false "Category slug or UUID"
// @Param is_active query bool false "Filter by active flag; omit for all"
// @Success 200 {object} response.Body{data=[]dto.AdminProductListItem}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/products [get]
func (h *AdminCatalogHandler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	isActive, err := service.ParseOptionalBool(c.Query("is_active"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	items, meta, err := h.admin.ListProducts(c.Request.Context(), dto.AdminListProductsQuery{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("q"),
		Category: c.Query("category"),
		IsActive: isActive,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.JSONWithMeta(c, http.StatusOK, items, meta)
}

// GetProduct godoc
// @Summary Get admin product detail including inactive
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/products/{id} [get]
func (h *AdminCatalogHandler) GetProduct(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	item, isActive, err := h.admin.GetProduct(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"product": item, "is_active": isActive})
}

// CreateProduct godoc
// @Summary Create a footwear product
// @Description Description is required and must be 20 to 2000 characters after trim.
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body dto.UpsertProductRequest true "Product payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/products [post]
func (h *AdminCatalogHandler) CreateProduct(c *gin.Context) {
	var req dto.UpsertProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid product payload")
		return
	}
	item, err := h.admin.CreateProduct(c.Request.Context(), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// UpdateProduct godoc
// @Summary Update a footwear product, including reactivation
// @Description Description is required and must be 20 to 2000 characters after trim.
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param body body dto.UpsertProductRequest true "Product payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/products/{id} [put]
func (h *AdminCatalogHandler) UpdateProduct(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpsertProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid product payload")
		return
	}
	item, err := h.admin.UpdateProduct(c.Request.Context(), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// DeactivateProduct godoc
// @Summary Deactivate a product from the public catalog
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/products/{id} [delete]
func (h *AdminCatalogHandler) DeactivateProduct(c *gin.Context) {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.admin.DeactivateProduct(c.Request.Context(), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deactivated": true})
}

// CreateVariant godoc
// @Summary Add a size variant and stock
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param body body dto.UpsertVariantRequest true "Variant payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/products/{id}/variants [post]
func (h *AdminCatalogHandler) CreateVariant(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpsertVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid variant payload")
		return
	}
	item, err := h.admin.CreateVariant(c.Request.Context(), productID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// UpdateVariant godoc
// @Summary Update a size variant and stock
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param variantId path string true "Variant ID"
// @Param body body dto.UpsertVariantRequest true "Variant payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/variants/{variantId} [put]
func (h *AdminCatalogHandler) UpdateVariant(c *gin.Context) {
	variantID, ok := parseUUIDParam(c, "variantId")
	if !ok {
		return
	}
	var req dto.UpsertVariantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid variant payload")
		return
	}
	item, err := h.admin.UpdateVariant(c.Request.Context(), variantID, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// UploadImage godoc
// @Summary Upload a product image to Silo
// @Tags admin
// @Security BearerAuth
// @Accept mpfd
// @Produce json
// @Param id path string true "Product ID"
// @Param file formData file true "JPEG, PNG, or WebP up to 5MB"
// @Param is_primary formData bool false "Mark as primary image"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /admin/products/{id}/images [post]
func (h *AdminCatalogHandler) UploadImage(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	if err := c.Request.ParseMultipartForm(6 << 20); err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid multipart form")
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "image file is required")
		return
	}
	defer file.Close()

	isPrimary := c.PostForm("is_primary") == "true" || c.PostForm("is_primary") == "1"
	item, err := h.admin.UploadProductImage(
		c.Request.Context(),
		productID,
		header.Filename,
		file,
		header.Size,
		isPrimary,
	)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Created(c, item)
}

// SetPrimaryImage godoc
// @Summary Mark a product image as the primary photo
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Product ID"
// @Param imageId path string true "Image ID"
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/products/{id}/images/{imageId}/primary [put]
func (h *AdminCatalogHandler) SetPrimaryImage(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	imageID, ok := parseUUIDParam(c, "imageId")
	if !ok {
		return
	}
	item, err := h.admin.SetPrimaryImage(c.Request.Context(), productID, imageID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, item)
}

// DeleteImage godoc
// @Summary Delete a product image
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param id path string true "Product ID"
// @Param imageId path string true "Image ID"
// @Success 200 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /admin/products/{id}/images/{imageId} [delete]
func (h *AdminCatalogHandler) DeleteImage(c *gin.Context) {
	productID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	imageID, ok := parseUUIDParam(c, "imageId")
	if !ok {
		return
	}
	if err := h.admin.DeleteProductImage(c.Request.Context(), productID, imageID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func parseUUIDParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		response.FailMessage(c, http.StatusBadRequest, "validation", "invalid "+name)
		return uuid.Nil, false
	}
	return id, true
}
