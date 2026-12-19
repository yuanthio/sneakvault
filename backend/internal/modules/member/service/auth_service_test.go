package service

import (
	"context"
	"strings"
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

type memoryUserRepo struct {
	byEmail map[string]*entity.User
	byID    map[uuid.UUID]*entity.User
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{
		byEmail: make(map[string]*entity.User),
		byID:    make(map[uuid.UUID]*entity.User),
	}
}

func (r *memoryUserRepo) Create(_ context.Context, user *entity.User) error {
	email := strings.ToLower(user.Email)
	if _, exists := r.byEmail[email]; exists {
		return apperrors.Conflict("email already registered")
	}
	clone := *user
	r.byEmail[email] = &clone
	r.byID[user.ID] = &clone
	return nil
}

func (r *memoryUserRepo) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	user, ok := r.byEmail[strings.ToLower(email)]
	if !ok {
		return nil, apperrors.NotFound("user not found")
	}
	clone := *user
	return &clone, nil
}

func (r *memoryUserRepo) FindByID(_ context.Context, id uuid.UUID) (*entity.User, error) {
	user, ok := r.byID[id]
	if !ok {
		return nil, apperrors.NotFound("user not found")
	}
	clone := *user
	return &clone, nil
}

func (r *memoryUserRepo) UpdateRoleAndPassword(_ context.Context, id uuid.UUID, role, passwordHash string) error {
	user, ok := r.byID[id]
	if !ok {
		return apperrors.NotFound("user not found")
	}
	user.Role = role
	user.PasswordHash = passwordHash
	r.byEmail[strings.ToLower(user.Email)] = user
	return nil
}

type memoryBlacklist struct {
	items map[string]time.Time
}

func newMemoryBlacklist() *memoryBlacklist {
	return &memoryBlacklist{items: make(map[string]time.Time)}
}

func (b *memoryBlacklist) Blacklist(_ context.Context, jti string, ttl time.Duration) error {
	b.items[jti] = time.Now().UTC().Add(ttl)
	return nil
}

func (b *memoryBlacklist) IsBlacklisted(_ context.Context, jti string) (bool, error) {
	expires, ok := b.items[jti]
	if !ok {
		return false, nil
	}
	return time.Now().UTC().Before(expires), nil
}

func TestAuthServiceRegisterAndLogin(t *testing.T) {
	repo := newMemoryUserRepo()
	blacklist := newMemoryBlacklist()
	svc := NewAuthService(repo, blacklist, config.JWTConfig{
		Secret:     "ci-test-jwt-secret-change-me-32chars!!",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
	}, zerolog.Nop())

	registered, err := svc.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Member",
		Email:    "ada@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if registered.AccessToken == "" || registered.RefreshToken == "" {
		t.Fatal("expected access and refresh tokens")
	}
	if registered.User.Role != entity.RoleMember {
		t.Fatalf("expected member role, got %s", registered.User.Role)
	}

	stored, err := repo.FindByEmail(context.Background(), "ada@example.com")
	if err != nil {
		t.Fatalf("find user: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("secret123")); err != nil {
		t.Fatal("password was not bcrypt-hashed")
	}

	if _, err := svc.Register(context.Background(), dto.RegisterRequest{
		Name:     "Ada Again",
		Email:    "ada@example.com",
		Password: "secret123",
	}); err == nil {
		t.Fatal("expected duplicate email conflict")
	}

	loggedIn, err := svc.Login(context.Background(), dto.LoginRequest{
		Email:    "ada@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loggedIn.AccessToken == "" {
		t.Fatal("expected access token on login")
	}

	if _, err := svc.Login(context.Background(), dto.LoginRequest{
		Email:    "ada@example.com",
		Password: "wrong-password",
	}); err == nil {
		t.Fatal("expected bad password to fail")
	}

	if err := svc.Logout(context.Background(), loggedIn.AccessToken, loggedIn.RefreshToken); err != nil {
		t.Fatalf("logout: %v", err)
	}
}

func TestEnsureAdminCreatesAndPromotes(t *testing.T) {
	repo := newMemoryUserRepo()
	svc := NewAuthService(repo, newMemoryBlacklist(), config.JWTConfig{
		Secret:     "ci-test-jwt-secret-change-me-32chars!!",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * time.Hour,
	}, zerolog.Nop())

	if err := svc.EnsureAdmin(context.Background(), "yosef.c@example.com", "AdminSneakVault1!", "Admin"); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	admin, err := repo.FindByEmail(context.Background(), "yosef.c@example.com")
	if err != nil {
		t.Fatalf("find admin: %v", err)
	}
	if admin.Role != entity.RoleAdmin {
		t.Fatalf("role=%s want admin", admin.Role)
	}

	if _, err := svc.Register(context.Background(), dto.RegisterRequest{
		Name:     "Member",
		Email:    "member@example.com",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register member: %v", err)
	}
	if err := svc.EnsureAdmin(context.Background(), "member@example.com", "AdminSneakVault1!", "Admin"); err != nil {
		t.Fatalf("promote: %v", err)
	}
	promoted, err := repo.FindByEmail(context.Background(), "member@example.com")
	if err != nil {
		t.Fatalf("find promoted: %v", err)
	}
	if promoted.Role != entity.RoleAdmin {
		t.Fatalf("promoted role=%s", promoted.Role)
	}
}
