package service

import (
	"context"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/config"
	"github.com/yuanthio/sneakvault/backend/internal/platform/redis"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
	"github.com/yuanthio/sneakvault/backend/internal/shared/middleware"
)

const bcryptCost = 12

// AuthService handles registration, login, and logout.
type AuthService struct {
	users     repository.UserRepository
	blacklist redis.TokenBlacklist
	jwt       config.JWTConfig
	log       zerolog.Logger
}

func NewAuthService(
	users repository.UserRepository,
	blacklist redis.TokenBlacklist,
	jwtCfg config.JWTConfig,
	log zerolog.Logger,
) *AuthService {
	return &AuthService{
		users:     users,
		blacklist: blacklist,
		jwt:       jwtCfg,
		log:       log,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthTokensResponse, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if name == "" || email == "" {
		return nil, apperrors.Validation("name and email are required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, apperrors.Internal("failed to hash password", err)
	}

	user := &entity.User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         entity.RoleMember,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	tokens, err := s.issueTokens(user)
	if err != nil {
		return nil, err
	}
	s.log.Info().Str("user_id", user.ID.String()).Msg("member registered")
	return tokens, nil
}

// EnsureAdmin creates or promotes the configured store admin account.
func (s *AuthService) EnsureAdmin(ctx context.Context, email, password, name string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	name = strings.TrimSpace(name)
	if email == "" || password == "" {
		return nil
	}
	if len(password) < 8 {
		return apperrors.Validation("ADMIN_PASSWORD must be at least 8 characters")
	}
	if name == "" {
		name = "SneakVault Admin"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return apperrors.Internal("failed to hash admin password", err)
	}

	existing, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != apperrors.KindNotFound {
			return err
		}
		user := &entity.User{
			ID:           uuid.New(),
			Name:         name,
			Email:        email,
			PasswordHash: string(hash),
			Role:         entity.RoleAdmin,
		}
		if createErr := s.users.Create(ctx, user); createErr != nil {
			return createErr
		}
		s.log.Info().Str("email", email).Msg("admin account created")
		return nil
	}

	if err := s.users.UpdateRoleAndPassword(ctx, existing.ID, entity.RoleAdmin, string(hash)); err != nil {
		return err
	}
	s.log.Info().Str("user_id", existing.ID.String()).Msg("admin account ensured")
	return nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthTokensResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if appErr, ok := apperrors.AsAppError(err); ok && appErr.Kind == apperrors.KindNotFound {
			s.log.Warn().Str("email", email).Msg("login failed: unknown email")
			return nil, apperrors.Unauthorized("invalid email or password")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		s.log.Warn().Str("user_id", user.ID.String()).Msg("login failed: bad password")
		return nil, apperrors.Unauthorized("invalid email or password")
	}

	tokens, err := s.issueTokens(user)
	if err != nil {
		return nil, err
	}
	s.log.Info().Str("user_id", user.ID.String()).Msg("member logged in")
	return tokens, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken string, refreshToken string) error {
	if accessToken == "" {
		return apperrors.Unauthorized("missing access token")
	}

	claims := &middleware.AccessClaims{}
	token, err := jwt.ParseWithClaims(accessToken, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.jwt.Secret), nil
	})
	if err != nil || !token.Valid || claims.ID == "" {
		return apperrors.Unauthorized("invalid or expired token")
	}
	if claims.Type != "" && claims.Type != middleware.TokenTypeAccess {
		return apperrors.Unauthorized("invalid access token")
	}

	if err := s.blacklist.Blacklist(ctx, claims.ID, middleware.RemainingTTL(claims.ExpiresAt)); err != nil {
		return apperrors.Internal("failed to blacklist access token", err)
	}

	if refreshToken != "" {
		refreshClaims, err := middleware.ParseRefreshToken(s.jwt.Secret, refreshToken)
		if err == nil && refreshClaims.ID != "" {
			if blErr := s.blacklist.Blacklist(ctx, refreshClaims.ID, middleware.RemainingTTL(refreshClaims.ExpiresAt)); blErr != nil {
				return apperrors.Internal("failed to blacklist refresh token", blErr)
			}
		}
	}

	s.log.Info().Str("user_id", claims.UserID).Msg("member logged out")
	return nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*dto.AuthTokensResponse, error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil, apperrors.Validation("refresh_token is required")
	}

	claims, err := middleware.ParseRefreshToken(s.jwt.Secret, refreshToken)
	if err != nil {
		s.log.Warn().Msg("refresh failed: invalid or expired token")
		return nil, apperrors.Unauthorized("invalid or expired refresh token")
	}

	blacklisted, err := s.blacklist.IsBlacklisted(ctx, claims.ID)
	if err != nil {
		return nil, apperrors.Internal("failed to check refresh token blacklist", err)
	}
	if blacklisted {
		s.log.Warn().Str("user_id", claims.UserID).Msg("refresh failed: revoked token")
		return nil, apperrors.Unauthorized("refresh token has been revoked")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid refresh token")
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		s.log.Warn().Str("user_id", claims.UserID).Msg("refresh failed: user not found")
		return nil, apperrors.Unauthorized("invalid or expired refresh token")
	}
	if claims.TokenVersion != user.TokenVersion {
		s.log.Warn().Str("user_id", claims.UserID).Msg("refresh failed: token version mismatch")
		return nil, apperrors.Unauthorized("refresh token has been revoked")
	}

	// Rotate first so a stolen copy of the old refresh token cannot be reused.
	if err := s.blacklist.Blacklist(ctx, claims.ID, middleware.RemainingTTL(claims.ExpiresAt)); err != nil {
		return nil, apperrors.Internal("failed to rotate refresh token", err)
	}

	tokens, err := s.issueTokens(user)
	if err != nil {
		return nil, err
	}
	s.log.Info().Str("user_id", user.ID.String()).Msg("refresh token rotated")
	return tokens, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := toUserResponse(user)
	return &resp, nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*dto.UserResponse, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 {
		return nil, apperrors.Validation("name must be at least 2 characters")
	}
	if err := s.users.UpdateName(ctx, userID, name); err != nil {
		return nil, err
	}
	return s.GetProfile(ctx, userID)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	if req.CurrentPassword == req.NewPassword {
		return apperrors.Validation("new password must be different from the current password")
	}
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 72 {
		return apperrors.Validation("new password must be between 8 and 72 characters")
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		s.log.Warn().Str("user_id", userID.String()).Msg("password change failed: bad current password")
		return apperrors.Unauthorized("current password is incorrect")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcryptCost)
	if err != nil {
		return apperrors.Internal("failed to hash password", err)
	}
	if err := s.users.UpdatePasswordAndBumpTokenVersion(ctx, userID, string(hash)); err != nil {
		return err
	}
	s.log.Info().Str("user_id", userID.String()).Msg("member password changed")
	return nil
}

func toUserResponse(user *entity.User) dto.UserResponse {
	return dto.UserResponse{
		ID:    user.ID.String(),
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
}

func (s *AuthService) issueTokens(user *entity.User) (*dto.AuthTokensResponse, error) {
	accessToken, _, accessExp, err := middleware.IssueAccessToken(
		s.jwt.Secret,
		user.ID.String(),
		user.Role,
		user.TokenVersion,
		s.jwt.AccessTTL,
	)
	if err != nil {
		return nil, apperrors.Internal("failed to issue access token", err)
	}

	refreshToken, _, _, err := middleware.IssueRefreshToken(
		s.jwt.Secret,
		user.ID.String(),
		user.TokenVersion,
		s.jwt.RefreshTTL,
	)
	if err != nil {
		return nil, apperrors.Internal("failed to issue refresh token", err)
	}

	expiresIn := int64(time.Until(accessExp).Seconds())
	if expiresIn < 0 {
		expiresIn = 0
	}

	return &dto.AuthTokensResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         toUserResponse(user),
	}, nil
}
