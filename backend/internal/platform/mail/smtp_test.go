package mail

import (
	"bytes"
	"context"
	"errors"
	"net/textproto"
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

func TestSMTPMailerRejectsHeaderInjectionBeforeDial(t *testing.T) {
	mailer := NewSMTPMailer(config.SMTPConfig{
		Host:     "127.0.0.1",
		Port:     "1",
		Username: "user",
		Password: "app-password",
		From:     "store@example.com",
	})
	err := mailer.SendPasswordReset(context.Background(), "ada@example.com\r\nBcc: attacker@example.com", "http://localhost:3000/reset-password?token=secret")
	if err == nil {
		t.Fatal("expected injected recipient to fail")
	}
	if strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "app-password") {
		t.Fatal("smtp error must not include reset token or password")
	}
	if strings.Contains(err.Error(), "smtp dial") {
		t.Fatal("header injection must fail before dialing smtp")
	}
}

func TestClassifySMTPDataCloseRetriesDefiniteRejection(t *testing.T) {
	rejected := classifySMTPDataClose(&textproto.Error{Code: 550, Msg: "mailbox unavailable"})
	if !errors.Is(rejected, ErrSMTPNotAccepted) {
		t.Fatalf("550 must be retryable, got %v", rejected)
	}
	unknown := classifySMTPDataClose(errors.New("connection reset"))
	if !errors.Is(unknown, ErrSMTPOutcomeUnknown) {
		t.Fatalf("dropped close must stay unknown, got %v", unknown)
	}
}

func TestWriteSMTPDataDotStuffsLeadingPeriod(t *testing.T) {
	var buf bytes.Buffer
	if err := writeSMTPData(&buf, "hello\n.\nworld"); err != nil {
		t.Fatalf("write: %v", err)
	}
	if got := buf.String(); got != "hello\r\n..\r\nworld\r\n" {
		t.Fatalf("dot stuffing=%q", got)
	}
}
