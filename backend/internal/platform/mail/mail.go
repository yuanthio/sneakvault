package mail

import "context"

// PasswordResetMailer sends the password-reset link. Implementations must not log the URL.
type PasswordResetMailer interface {
	SendPasswordReset(ctx context.Context, toEmail, resetURL string) error
}
