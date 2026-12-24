package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type memoryBlacklist struct {
	blocked map[string]struct{}
}

func (m *memoryBlacklist) Blacklist(context.Context, string, time.Duration) error { return nil }
func (m *memoryBlacklist) IsBlacklisted(_ context.Context, jti string) (bool, error) {
	_, ok := m.blocked[jti]
	return ok, nil
}

type memoryTokenVersions struct {
	versions map[string]int
}

func (m *memoryTokenVersions) CurrentTokenVersion(_ context.Context, userID string) (int, error) {
	if m == nil || m.versions == nil {
		return 0, nil
	}
	return m.versions[userID], nil
}

func TestJWTAuthRejectsMissingAndInvalidTokens(t *testing.T) {
	t.Parallel()

	secret := "phase6-test-jwt-secret-at-least-32chars"
	blacklist := &memoryBlacklist{blocked: map[string]struct{}{}}
	userID := uuid.NewString()
	versions := &memoryTokenVersions{versions: map[string]int{userID: 0}}

	router := gin.New()
	router.GET("/secure", JWTAuth(secret, blacklist, versions), func(c *gin.Context) {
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

	token, jti, _, err := IssueAccessToken(secret, userID, "member", 0, time.Hour)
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

func TestJWTAuthRejectsStaleTokenVersion(t *testing.T) {
	t.Parallel()

	secret := "phase6-test-jwt-secret-at-least-32chars"
	blacklist := &memoryBlacklist{blocked: map[string]struct{}{}}
	userID := uuid.NewString()
	versions := &memoryTokenVersions{versions: map[string]int{userID: 1}}

	router := gin.New()
	router.GET("/secure", JWTAuth(secret, blacklist, versions), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token, _, _, err := IssueAccessToken(secret, userID, "member", 0, time.Hour)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("stale token version: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
