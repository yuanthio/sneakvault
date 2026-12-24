package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryPasswordResetRepo struct {
	mu     sync.Mutex
	byID   map[uuid.UUID]*entity.PasswordResetToken
	byHash map[string]uuid.UUID
}

func newMemoryPasswordResetRepo() *memoryPasswordResetRepo {
	return &memoryPasswordResetRepo{
		byID:   make(map[uuid.UUID]*entity.PasswordResetToken),
		byHash: make(map[string]uuid.UUID),
	}
}

func (r *memoryPasswordResetRepo) Create(_ context.Context, token *entity.PasswordResetToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	clone := *token
	r.byID[token.ID] = &clone
	r.byHash[token.TokenHash] = token.ID
	return nil
}

func (r *memoryPasswordResetRepo) FindByHash(_ context.Context, tokenHash string) (*entity.PasswordResetToken, error) {
	return r.findByHash(tokenHash)
}

func (r *memoryPasswordResetRepo) FindByHashForUpdate(_ context.Context, tokenHash string) (*entity.PasswordResetToken, error) {
	return r.findByHash(tokenHash)
}

func (r *memoryPasswordResetRepo) findByHash(tokenHash string) (*entity.PasswordResetToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, ok := r.byHash[tokenHash]
	if !ok {
		return nil, apperrors.NotFound("reset token not found")
	}
	clone := *r.byID[id]
	return &clone, nil
}

func (r *memoryPasswordResetRepo) MarkUsed(_ context.Context, id uuid.UUID, usedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	token, ok := r.byID[id]
	if !ok || token.UsedAt != nil {
		return apperrors.Validation("reset token is invalid or expired")
	}
	used := usedAt
	token.UsedAt = &used
	return nil
}

func (r *memoryPasswordResetRepo) InvalidateActiveByUserID(_ context.Context, userID uuid.UUID, usedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, token := range r.byID {
		if token.UserID == userID && token.UsedAt == nil {
			used := usedAt
			token.UsedAt = &used
		}
	}
	return nil
}

func (r *memoryPasswordResetRepo) storedHashes() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.byID))
	for _, token := range r.byID {
		out = append(out, token.TokenHash)
	}
	return out
}

type fakePasswordResetMailer struct {
	mu   sync.Mutex
	sent []fakeResetMail
	err  error
}

type fakeResetMail struct {
	to  string
	url string
}

func (m *fakePasswordResetMailer) SendPasswordReset(_ context.Context, toEmail, resetURL string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, fakeResetMail{to: toEmail, url: resetURL})
	return nil
}

func (m *fakePasswordResetMailer) lastURL() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		return ""
	}
	return m.sent[len(m.sent)-1].url
}

func (m *fakePasswordResetMailer) sentCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sent)
}

func newTestPasswordResetService(t *testing.T) (*PasswordResetService, *AuthService, *memoryUserRepo, *memoryPasswordResetRepo, *fakePasswordResetMailer) {
	t.Helper()
	users := newMemoryUserRepo()
	tokens := newMemoryPasswordResetRepo()
	mailer := &fakePasswordResetMailer{}
	auth := NewAuthService(users, newMemoryBlacklist(), config.JWTConfig{
		Secret:     "ci-test-jwt-secret-change-me-32chars!!",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
	}, zerolog.Nop())
	reset := NewPasswordResetService(users, tokens, passthroughTX{}, mailer, "http://localhost:3000", zerolog.Nop())
	reset.minForgotWait = 0
	return reset, auth, users, tokens, mailer
}

func tokenFromResetURL(t *testing.T, resetURL string) string {
	t.Helper()
	parsed, err := url.Parse(resetURL)
	if err != nil {
		t.Fatalf("parse reset url: %v", err)
	}
	token := parsed.Query().Get("token")
	if token == "" {
		t.Fatal("expected reset token in mailer url")
	}
	return token
}

func TestForgotPasswordReturnsGenericResponse(t *testing.T) {
	reset, auth, _, tokens, mailer := newTestPasswordResetService(t)
	if _, err := auth.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}

	unknown, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "missing@example.com"})
	if err != nil {
		t.Fatalf("unknown forgot: %v", err)
	}
	known, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "ada@example.com"})
	if err != nil {
		t.Fatalf("known forgot: %v", err)
	}
	if unknown.Message != known.Message || unknown.Message != forgotPasswordGenericMessage {
		t.Fatalf("expected identical generic responses, got %q and %q", unknown.Message, known.Message)
	}
	reset.mailWG.Wait()
	if mailer.sentCount() != 1 {
		t.Fatalf("expected one reset email, got %d", mailer.sentCount())
	}

	raw := tokenFromResetURL(t, mailer.lastURL())
	if strings.Contains(known.Message, raw) {
		t.Fatal("generic response must not include the reset token")
	}
	for _, stored := range tokens.storedHashes() {
		if stored == raw {
			t.Fatal("raw reset token must not be stored")
		}
		if stored != hashResetToken(raw) {
			t.Fatalf("stored hash mismatch")
		}
	}
}

func TestForgotPasswordStillGenericWhenMailerFails(t *testing.T) {
	reset, auth, _, _, mailer := newTestPasswordResetService(t)
	if _, err := auth.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	mailer.err = errors.New("smtp unavailable")

	result, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "ada@example.com"})
	if err != nil {
		t.Fatalf("forgot password: %v", err)
	}
	reset.mailWG.Wait()
	if result.Message != forgotPasswordGenericMessage {
		t.Fatalf("expected generic message, got %q", result.Message)
	}
}

func TestResetPasswordRejectsExpiredToken(t *testing.T) {
	reset, auth, _, _, mailer := newTestPasswordResetService(t)
	if _, err := auth.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "ada@example.com"}); err != nil {
		t.Fatalf("forgot: %v", err)
	}
	reset.mailWG.Wait()

	raw := tokenFromResetURL(t, mailer.lastURL())
	reset.now = func() time.Time { return time.Now().UTC().Add(31 * time.Minute) }

	err := reset.ResetPassword(context.Background(), dto.ResetPasswordRequest{
		Token:       raw,
		NewPassword: "newsecret1",
	})
	if err == nil {
		t.Fatal("expected expired token to fail")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation error, got %#v", err)
	}
}

func TestResetPasswordRejectsReusedToken(t *testing.T) {
	reset, auth, _, _, mailer := newTestPasswordResetService(t)
	if _, err := auth.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "ada@example.com"}); err != nil {
		t.Fatalf("forgot: %v", err)
	}
	reset.mailWG.Wait()

	raw := tokenFromResetURL(t, mailer.lastURL())
	if err := reset.ResetPassword(context.Background(), dto.ResetPasswordRequest{
		Token:       raw,
		NewPassword: "newsecret1",
	}); err != nil {
		t.Fatalf("first reset: %v", err)
	}

	err := reset.ResetPassword(context.Background(), dto.ResetPasswordRequest{
		Token:       raw,
		NewPassword: "anotherpw1",
	})
	if err == nil {
		t.Fatal("expected reused token to fail")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation error, got %#v", err)
	}
}

func TestResetPasswordSucceedsAndRevokesRefreshTokens(t *testing.T) {
	reset, auth, users, _, mailer := newTestPasswordResetService(t)
	registered, err := auth.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "ada@example.com"}); err != nil {
		t.Fatalf("forgot: %v", err)
	}
	reset.mailWG.Wait()

	raw := tokenFromResetURL(t, mailer.lastURL())
	if err := reset.ResetPassword(context.Background(), dto.ResetPasswordRequest{
		Token:       raw,
		NewPassword: "newsecret1",
	}); err != nil {
		t.Fatalf("reset: %v", err)
	}

	stored, err := users.FindByEmail(context.Background(), "ada@example.com")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("newsecret1")); err != nil {
		t.Fatal("new password was not bcrypt-hashed")
	}
	if stored.TokenVersion != 1 {
		t.Fatalf("token_version=%d want 1", stored.TokenVersion)
	}

	if _, err := auth.Refresh(context.Background(), registered.RefreshToken); err == nil {
		t.Fatal("expected old refresh token to fail after password reset")
	}
	if _, err := auth.Login(context.Background(), dto.LoginRequest{
		Email:    "ada@example.com",
		Password: "secret123",
	}); err == nil {
		t.Fatal("expected old password to fail after reset")
	}
	loggedIn, err := auth.Login(context.Background(), dto.LoginRequest{
		Email:    "ada@example.com",
		Password: "newsecret1",
	})
	if err != nil {
		t.Fatalf("login with new password: %v", err)
	}
	if _, err := auth.Refresh(context.Background(), loggedIn.RefreshToken); err != nil {
		t.Fatalf("refresh after login with new password: %v", err)
	}
}

func TestForgotPasswordPadsUnknownAndKnownResponses(t *testing.T) {
	reset, auth, _, _, mailer := newTestPasswordResetService(t)
	reset.minForgotWait = 40 * time.Millisecond
	if _, err := auth.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}

	unknownStart := time.Now()
	if _, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "missing@example.com"}); err != nil {
		t.Fatalf("unknown forgot: %v", err)
	}
	if time.Since(unknownStart) < 40*time.Millisecond {
		t.Fatal("unknown forgot-password returned before the timing budget")
	}

	knownStart := time.Now()
	if _, err := reset.ForgotPassword(context.Background(), dto.ForgotPasswordRequest{Email: "ada@example.com"}); err != nil {
		t.Fatalf("known forgot: %v", err)
	}
	if time.Since(knownStart) < 40*time.Millisecond {
		t.Fatal("known forgot-password returned before the timing budget")
	}
	reset.mailWG.Wait()
	if mailer.sentCount() != 1 {
		t.Fatalf("expected one reset email, got %d", mailer.sentCount())
	}
}
