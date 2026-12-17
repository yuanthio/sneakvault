package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// Body is the standard JSON envelope for successful responses.
type Body struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorBody is the standard JSON envelope for failures.
type ErrorBody struct {
	Success bool   `json:"success"`
	Error   Error  `json:"error"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Meta carries pagination metadata.
type Meta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

// PaginationInput normalizes page/page_size query values.
type PaginationInput struct {
	Page     int
	PageSize int
}

func NormalizePagination(page, pageSize int) PaginationInput {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return PaginationInput{Page: page, PageSize: pageSize}
}

func (p PaginationInput) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func BuildMeta(page, pageSize int, totalItems int64) Meta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = int((totalItems + int64(pageSize) - 1) / int64(pageSize))
	}
	return Meta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}

func JSON(c *gin.Context, status int, data interface{}) {
	c.JSON(status, Body{Success: true, Data: data})
}

func JSONWithMeta(c *gin.Context, status int, data interface{}, meta Meta) {
	c.JSON(status, Body{Success: true, Data: data, Meta: &meta})
}

func Fail(c *gin.Context, err error) {
	status := apperrors.HTTPStatus(err)
	code := "internal"
	if appErr, ok := apperrors.AsAppError(err); ok {
		code = string(appErr.Kind)
	}
	c.JSON(status, ErrorBody{
		Success: false,
		Error: Error{
			Code:    code,
			Message: apperrors.ClientMessage(err),
		},
	})
}

func FailMessage(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorBody{
		Success: false,
		Error: Error{
			Code:    code,
			Message: message,
		},
	})
}

func OK(c *gin.Context, data interface{}) {
	JSON(c, http.StatusOK, data)
}

func Created(c *gin.Context, data interface{}) {
	JSON(c, http.StatusCreated, data)
}
