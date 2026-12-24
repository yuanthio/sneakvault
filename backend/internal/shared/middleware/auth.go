package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/response"
)

// TokenVersionReader returns the current account token version used to revoke JWTs.
type TokenVersionReader interface {
	CurrentTokenVersion(ctx context.Context, userID string) (int, error)
}

const (
	ContextUserIDKey = "user_id"
	ContextRoleKey   = "role"
	ContextJTITKey   = "jti"
)

// AccessClaims is the JWT payload for member/admin access tokens.
type AccessClaims struct {
	UserID       string `json:"uid"`
	Role         string `json:"role"`
	Type         string `json:"typ"`
	TokenVersion int    `json:"tv"`
	jwt.RegisteredClaims
}

// JWTAuth validates Bearer access tokens and rejects blacklisted JTIs.
func JWTAuth(secret string, blacklist redis.TokenBlacklist, versions TokenVersionReader) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			response.FailMessage(c, 401, "unauthorized", "missing or invalid authorization header")
			c.Abort()
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		claims := &AccessClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			response.FailMessage(c, 401, "unauthorized", "invalid or expired token")
			c.Abort()
			return
		}

		if claims.ID == "" || claims.UserID == "" || (claims.Type != "" && claims.Type != TokenTypeAccess) {
			response.FailMessage(c, 401, "unauthorized", "invalid token claims")
			c.Abort()
			return
		}

		blacklisted, err := blacklist.IsBlacklisted(c.Request.Context(), claims.ID)
		if err != nil {
			response.FailMessage(c, 500, "internal", "token validation unavailable")
			c.Abort()
			return
		}
		if blacklisted {
			response.FailMessage(c, 401, "unauthorized", "token has been revoked")
			c.Abort()
			return
		}

		if versions == nil {
			response.FailMessage(c, 500, "internal", "token validation unavailable")
			c.Abort()
			return
		}
		if _, parseErr := uuid.Parse(claims.UserID); parseErr != nil {
			response.FailMessage(c, 401, "unauthorized", "invalid token claims")
			c.Abort()
			return
		}
		currentVersion, err := versions.CurrentTokenVersion(c.Request.Context(), claims.UserID)
		if err != nil {
			if appErr, ok := apperrors.AsAppError(err); ok && appErr.Kind == apperrors.KindNotFound {
				response.FailMessage(c, 401, "unauthorized", "invalid or expired token")
				c.Abort()
				return
			}
			response.FailMessage(c, 500, "internal", "token validation unavailable")
			c.Abort()
			return
		}
		if claims.TokenVersion != currentVersion {
			response.FailMessage(c, 401, "unauthorized", "token has been revoked")
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextRoleKey, claims.Role)
		c.Set(ContextJTITKey, claims.ID)
		c.Next()
	}
}

// IssueAccessToken creates a signed HS256 access token (used by member module later).
func IssueAccessToken(secret string, userID, role string, tokenVersion int, ttl time.Duration) (tokenString string, jti string, expiresAt time.Time, err error) {
	jti = uuid.NewString()
	expiresAt = time.Now().UTC().Add(ttl)
	claims := AccessClaims{
		UserID:       userID,
		Role:         role,
		Type:         TokenTypeAccess,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err = token.SignedString([]byte(secret))
	return tokenString, jti, expiresAt, err
}
