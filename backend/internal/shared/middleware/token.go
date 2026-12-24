package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// RefreshClaims is the JWT payload for refresh tokens.
type RefreshClaims struct {
	UserID       string `json:"uid"`
	Type         string `json:"typ"`
	TokenVersion int    `json:"tv"`
	jwt.RegisteredClaims
}

// IssueRefreshToken creates a signed HS256 refresh token.
func IssueRefreshToken(secret string, userID string, tokenVersion int, ttl time.Duration) (tokenString string, jti string, expiresAt time.Time, err error) {
	jti = uuid.NewString()
	expiresAt = time.Now().UTC().Add(ttl)
	claims := RefreshClaims{
		UserID:       userID,
		Type:         TokenTypeRefresh,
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

// ParseRefreshToken validates a refresh token and returns its claims.
func ParseRefreshToken(secret, tokenString string) (*RefreshClaims, error) {
	claims := &RefreshClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token")
	}
	if claims.Type != TokenTypeRefresh || claims.ID == "" || claims.UserID == "" {
		return nil, fmt.Errorf("invalid refresh token claims")
	}
	return claims, nil
}

// RemainingTTL returns how long a token should stay blacklisted.
func RemainingTTL(expiresAt *jwt.NumericDate) time.Duration {
	if expiresAt == nil {
		return time.Minute
	}
	ttl := time.Until(expiresAt.Time)
	if ttl <= 0 {
		return time.Second
	}
	return ttl
}

// UserIDFromContext extracts the authenticated user id set by JWTAuth.
func UserIDFromContext(c *gin.Context) (uuid.UUID, error) {
	raw, ok := c.Get(ContextUserIDKey)
	if !ok {
		return uuid.Nil, fmt.Errorf("missing user id")
	}
	value, ok := raw.(string)
	if !ok || strings.TrimSpace(value) == "" {
		return uuid.Nil, fmt.Errorf("invalid user id")
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user id")
	}
	return id, nil
}

// AccessTokenMetaFromContext returns JTI and role placed by JWTAuth.
func AccessTokenMetaFromContext(c *gin.Context) (jti, role string) {
	if raw, ok := c.Get(ContextJTITKey); ok {
		jti, _ = raw.(string)
	}
	if raw, ok := c.Get(ContextRoleKey); ok {
		role, _ = raw.(string)
	}
	return jti, role
}

// BearerToken extracts the raw Bearer token from the Authorization header.
func BearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}
