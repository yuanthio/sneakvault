package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRequireAdminAllowsAdminAndRejectsMember(t *testing.T) {
	t.Parallel()

	secret := "phase7-test-jwt-secret-at-least-32chars"
	blacklist := &memoryBlacklist{blocked: map[string]struct{}{}}

	router := gin.New()
	router.GET("/admin", JWTAuth(secret, blacklist), RequireAdmin(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	memberToken, _, _, err := IssueAccessToken(secret, "user-1", "member", time.Hour)
	if err != nil {
		t.Fatalf("member token: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+memberToken)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("member status=%d want 403", rec.Code)
	}

	adminToken, _, _, err := IssueAccessToken(secret, "admin-1", "admin", time.Hour)
	if err != nil {
		t.Fatalf("admin token: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin status=%d body=%s", rec.Code, rec.Body.String())
	}
}
