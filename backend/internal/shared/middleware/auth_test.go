package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type memoryBlacklist struct {
	blocked map[string]struct{}
}

func (m *memoryBlacklist) Blacklist(context.Context, string, time.Duration) error { return nil }
func (m *memoryBlacklist) IsBlacklisted(_ context.Context, jti string) (bool, error) {
	_, ok := m.blocked[jti]
	return ok, nil
}

func TestJWTAuthRejectsMissingAndInvalidTokens(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	secret := "phase6-test-jwt-secret-at-least-32chars"
	blacklist := &memoryBlacklist{blocked: map[string]struct{}{}}

	router := gin.New()
	router.GET("/secure", JWTAuth(secret, blacklist), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: status=%d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.Header.Set("Authorization", "Bearer not-a-jwt")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token: status=%d", rec.Code)
	}

	token, jti, _, err := IssueAccessToken(secret, "user-1", "member", time.Hour)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid token: status=%d body=%s", rec.Code, rec.Body.String())
	}

	blacklist.blocked[jti] = struct{}{}
	req = httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("blacklisted token: status=%d", rec.Code)
	}
}
