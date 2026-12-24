package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestRequireAdminAllowsAdminAndRejectsMember(t *testing.T) {
	t.Parallel()

	secret := "phase7-test-jwt-secret-at-least-32chars"
	blacklist := &memoryBlacklist{blocked: map[string]struct{}{}}
	memberID := uuid.NewString()
	adminID := uuid.NewString()
	versions := &memoryTokenVersions{versions: map[string]int{memberID: 0, adminID: 0}}

	router := gin.New()
	router.GET("/admin", JWTAuth(secret, blacklist, versions), RequireAdmin(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	memberToken, _, _, err := IssueAccessToken(secret, memberID, "member", 0, time.Hour)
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

	adminToken, _, _, err := IssueAccessToken(secret, adminID, "admin", 0, time.Hour)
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
