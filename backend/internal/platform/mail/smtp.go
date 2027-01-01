package mail

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"

	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
)

const smtpTimeout = 10 * time.Second

// SMTPMailer sends transactional mail through Gmail SMTP with STARTTLS.
type SMTPMailer struct {
	cfg config.SMTPConfig
}

func NewSMTPMailer(cfg config.SMTPConfig) *SMTPMailer {
	return &SMTPMailer{cfg: cfg}
}

func (m *SMTPMailer) SendPasswordReset(ctx context.Context, toEmail, resetURL string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	if m == nil || !m.cfg.Enabled() {
		return fmt.Errorf("%w: smtp is not configured", ErrSMTPNotAccepted)
	}

	toEmail = strings.TrimSpace(toEmail)
	resetURL = strings.TrimSpace(resetURL)
	if toEmail == "" || resetURL == "" {
		return fmt.Errorf("reset recipient and url are required")
	}
	if err := rejectHeaderBreaks(resetURL); err != nil {
		return fmt.Errorf("reset url is invalid")
	}

	body := strings.Join([]string{
		"Use this link to choose a new password. It expires in 30 minutes and can be used once.",
		resetURL,
		"",
		"If you did not request a password reset, you can ignore this email.",
	}, "\r\n")
	return m.send(ctx, toEmail, "Reset your SneakVault password", "text/plain; charset=UTF-8", body, nil)
}

func (m *SMTPMailer) SendOrderStatus(ctx context.Context, msg OrderStatusMessage, beforeData OrderStatusBeforeData) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	if m == nil || !m.cfg.Enabled() {
		return fmt.Errorf("%w: smtp is not configured", ErrSMTPNotAccepted)
	}

	content, err := BuildOrderStatusEmail(msg)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	return m.send(ctx, content.To, content.Subject, content.ContentType, content.Body, beforeData)
}

func (m *SMTPMailer) send(ctx context.Context, toEmail, subject, contentType, body string, beforeData OrderStatusBeforeData) error {
	toEmail, err := normalizeMailbox(toEmail)
	if err != nil {
		return fmt.Errorf("%w: smtp recipient is invalid", ErrSMTPNotAccepted)
	}
	fromEmail, err := normalizeMailbox(m.cfg.From)
	if err != nil {
		return fmt.Errorf("%w: smtp sender is invalid", ErrSMTPNotAccepted)
	}
	if err := rejectHeaderBreaks(subject); err != nil || strings.TrimSpace(subject) == "" {
		return fmt.Errorf("%w: smtp subject is invalid", ErrSMTPNotAccepted)
	}
	if err := rejectHeaderBreaks(contentType); err != nil {
		return fmt.Errorf("%w: smtp content type is invalid", ErrSMTPNotAccepted)
	}

	addr := net.JoinHostPort(m.cfg.Host, m.cfg.Port)
	dialer := &net.Dialer{Timeout: smtpTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(smtpTimeout))
	}

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	defer client.Close()

	if err := client.StartTLS(&tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("%w: smtp auth failed", ErrSMTPNotAccepted)
	}
	if err := client.Mail(fromEmail); err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	if err := client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSMTPNotAccepted, err)
	}
	if beforeData != nil {
		if err := beforeData(); err != nil {
			// Closing the connection without the DATA terminator keeps an incomplete message unaccepted.
			_ = conn.Close()
			return err
		}
	}

	payload := strings.Join([]string{
		"From: " + fromEmail,
		"To: " + toEmail,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: " + contentType,
		"",
		body,
	}, "\r\n")
	if err := writeSMTPData(writer, payload); err != nil {
		// The terminating dot is written by Close. A body write failure means SMTP has not accepted the message.
		_ = conn.Close()
		return fmt.Errorf("%w: smtp data write failed", ErrSMTPNotAccepted)
	}
	if err := writer.Close(); err != nil {
		return classifySMTPDataClose(err)
	}
	// DATA close is the acceptance point. A later QUIT failure does not undo delivery.
	_ = client.Quit()
	return nil
}

// classifySMTPDataClose treats a 4xx/5xx DATA reply as a definite rejection.
// A dropped connection after the terminator may already have been accepted.
func classifySMTPDataClose(err error) error {
	if err == nil {
		return nil
	}
	var protoErr *textproto.Error
	if errors.As(err, &protoErr) && protoErr.Code >= 400 && protoErr.Code <= 599 {
		return fmt.Errorf("%w: smtp rejected the message", ErrSMTPNotAccepted)
	}
	return fmt.Errorf("%w", ErrSMTPOutcomeUnknown)
}

func normalizeMailbox(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("mailbox is required")
	}
	if err := rejectHeaderBreaks(raw); err != nil {
		return "", err
	}
	parsed, err := mail.ParseAddress(raw)
	if err != nil || parsed.Address == "" {
		return "", fmt.Errorf("mailbox is invalid")
	}
	if err := rejectHeaderBreaks(parsed.Address); err != nil {
		return "", err
	}
	return parsed.Address, nil
}

func rejectHeaderBreaks(value string) error {
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("header contains a line break")
	}
	return nil
}

// writeSMTPData writes CRLF lines and dot-stuffs a leading period so SMTP DATA cannot end early.
func writeSMTPData(w io.Writer, body string) error {
	normalized := strings.ReplaceAll(body, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, ".") {
			line = "." + line
		}
		if _, err := io.WriteString(w, line+"\r\n"); err != nil {
			return err
		}
	}
	return nil
}

func newMIMEBoundary() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "sneakvault-" + hex.EncodeToString(buf), nil
}
