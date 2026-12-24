package mail

import (
	"context"
	"strings"
	"testing"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

func TestSMTPMailerRejectsMissingConfigWithoutContactingGmail(t *testing.T) {
	mailer := NewSMTPMailer(config.SMTPConfig{
		Host: "smtp.gmail.com",
		Port: "587",
	})
	err := mailer.SendPasswordReset(context.Background(), "ada@example.com", "http://localhost:3000/reset-password?token=secret")
	if err == nil {
		t.Fatal("expected unconfigured smtp to fail")
	}
	if !strings.Contains(err.Error(), "smtp is not configured") {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(strings.ToLower(err.Error()), "password") {
		t.Fatal("smtp error must not include reset token or password")
	}
}
