package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

const RoleAdmin = "admin"

// RequireAdmin rejects authenticated users whose JWT role is not admin.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, role := AccessTokenMetaFromContext(c)
		if role != RoleAdmin {
			response.FailMessage(c, 403, "forbidden", "admin access required")
			c.Abort()
			return
		}
		c.Next()
	}
}
