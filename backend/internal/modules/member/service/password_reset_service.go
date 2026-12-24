package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

const (
	passwordResetTTL             = 30 * time.Minute
	forgotPasswordMinDuration    = 300 * time.Millisecond
	forgotPasswordMailTimeout    = 15 * time.Second
	forgotPasswordGenericMessage = "if the email is registered, a password reset link has been sent"
	invalidResetTokenMessage     = "reset token is invalid or expired"
)

// PasswordResetMailer delivers the reset link. Implementations must not log the URL.
type PasswordResetMailer interface {
	SendPasswordReset(ctx context.Context, toEmail, resetURL string) error
}

// PasswordResetService issues one-time hashed reset tokens and updates passwords.
type PasswordResetService struct {
	users         repository.UserRepository
	tokens        repository.PasswordResetRepository
	tx            postgres.TransactionManager
	mailer        PasswordResetMailer
	frontendURL   string
	log           zerolog.Logger
	now           func() time.Time
	minForgotWait time.Duration
	mailWG        sync.WaitGroup
}

func NewPasswordResetService(
	users repository.UserRepository,
	tokens repository.PasswordResetRepository,
	tx postgres.TransactionManager,
	mailer PasswordResetMailer,
	frontendURL string,
	log zerolog.Logger,
) *PasswordResetService {
	return &PasswordResetService{
		users:         users,
		tokens:        tokens,
		tx:            tx,
		mailer:        mailer,
		frontendURL:   strings.TrimRight(strings.TrimSpace(frontendURL), "/"),
		log:           log,
		now:           func() time.Time { return time.Now().UTC() },
		minForgotWait: forgotPasswordMinDuration,
	}
}

func (s *PasswordResetService) ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) (*dto.MessageResponse, error) {
	started := time.Now()
	defer s.waitForgotBudget(started)

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		return nil, apperrors.Validation("email is required")
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if appErr, ok := apperrors.AsAppError(err); ok && appErr.Kind == apperrors.KindNotFound {
			s.dummyResetWork()
			return s.genericForgotResponse(), nil
		}
		return nil, err
	}

	rawToken, tokenHash, err := newResetToken()
	if err != nil {
		s.log.Error().Str("user_id", user.ID.String()).Msg("password reset token generation failed")
		return s.genericForgotResponse(), nil
	}

	now := s.now()
	record := &entity.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: now.Add(passwordResetTTL),
		CreatedAt: now,
	}
	if err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if invErr := s.tokens.InvalidateActiveByUserID(txCtx, user.ID, now); invErr != nil {
			return invErr
		}
		return s.tokens.Create(txCtx, record)
	}); err != nil {
		s.log.Error().Err(err).Str("user_id", user.ID.String()).Msg("password reset token persist failed")
		return s.genericForgotResponse(), nil
	}

	s.enqueueResetEmail(user.ID.String(), user.Email, s.resetURL(rawToken))
	return s.genericForgotResponse(), nil
}

func (s *PasswordResetService) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error {
	rawToken := strings.TrimSpace(req.Token)
	if rawToken == "" {
		return apperrors.Validation(invalidResetTokenMessage)
	}
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
		return apperrors.Validation("new password must be between 8 and 72 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcryptCost)
	if err != nil {
		return apperrors.Internal("failed to hash password", err)
	}

	now := s.now()
	tokenHash := hashResetToken(rawToken)
	var userID uuid.UUID
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		token, findErr := s.tokens.FindByHashForUpdate(txCtx, tokenHash)
		if findErr != nil {
			if appErr, ok := apperrors.AsAppError(findErr); ok && appErr.Kind == apperrors.KindNotFound {
				return apperrors.Validation(invalidResetTokenMessage)
			}
			return findErr
		}
		if token.IsUsed() || token.IsExpired(now) {
			return apperrors.Validation(invalidResetTokenMessage)
		}
		if updErr := s.users.UpdatePasswordAndBumpTokenVersion(txCtx, token.UserID, string(hash)); updErr != nil {
			return updErr
		}
		if markErr := s.tokens.MarkUsed(txCtx, token.ID, now); markErr != nil {
			return markErr
		}
		if invErr := s.tokens.InvalidateActiveByUserID(txCtx, token.UserID, now); invErr != nil {
			return invErr
		}
		userID = token.UserID
		return nil
	})
	if err != nil {
		return err
	}

	s.log.Info().Str("user_id", userID.String()).Msg("member password reset completed")
	return nil
}

func (s *PasswordResetService) genericForgotResponse() *dto.MessageResponse {
	return &dto.MessageResponse{Message: forgotPasswordGenericMessage}
}

func (s *PasswordResetService) dummyResetWork() {
	_, _, _ = newResetToken()
}

func (s *PasswordResetService) waitForgotBudget(started time.Time) {
	if s.minForgotWait <= 0 {
		return
	}
	if remain := s.minForgotWait - time.Since(started); remain > 0 {
		time.Sleep(remain)
	}
}

func (s *PasswordResetService) enqueueResetEmail(userID, email, resetURL string) {
	s.mailWG.Add(1)
	go func() {
		defer s.mailWG.Done()
		ctx, cancel := context.WithTimeout(context.Background(), forgotPasswordMailTimeout)
		defer cancel()
		if s.mailer == nil {
			s.log.Error().Str("user_id", userID).Msg("password reset email failed: mailer unavailable")
			return
		}
		if err := s.mailer.SendPasswordReset(ctx, email, resetURL); err != nil {
			s.log.Error().Err(err).Str("user_id", userID).Msg("password reset email failed")
			return
		}
		s.log.Info().Str("user_id", userID).Msg("password reset email sent")
	}()
}

func (s *PasswordResetService) resetURL(rawToken string) string {
	base := s.frontendURL
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + "/reset-password?token=" + url.QueryEscape(rawToken)
}

func newResetToken() (rawToken string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	return rawToken, hashResetToken(rawToken), nil
}

func hashResetToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}
