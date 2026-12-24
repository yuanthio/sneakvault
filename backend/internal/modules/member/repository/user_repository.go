package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// UserRepository persists member accounts.
type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	UpdateRoleAndPassword(ctx context.Context, id uuid.UUID, role, passwordHash string) error
	UpdateName(ctx context.Context, id uuid.UUID, name string) error
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	UpdatePasswordAndBumpTokenVersion(ctx context.Context, id uuid.UUID, passwordHash string) error
}

type userRepository struct {
	store *postgres.Store
}

func NewUserRepository(store *postgres.Store) UserRepository {
	return &userRepository{store: store}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	const q = `
		INSERT INTO users (id, name, email, password_hash, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	now := time.Now().UTC()
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	if user.Role == "" {
		user.Role = entity.RoleMember
	}
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx,
		q,
		user.ID,
		user.Name,
		strings.ToLower(strings.TrimSpace(user.Email)),
		user.PasswordHash,
		user.Role,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.Conflict("email already registered")
		}
		return apperrors.Internal("failed to create user", err)
	}
	return nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	const q = `
		SELECT id, name, email, password_hash, role, token_version, created_at, updated_at
		FROM users
		WHERE email = $1
		LIMIT 1
	`
	row := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, strings.ToLower(strings.TrimSpace(email)))
	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user not found")
		}
		return nil, apperrors.Internal("failed to find user by email", err)
	}
	return user, nil
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	const q = `
		SELECT id, name, email, password_hash, role, token_version, created_at, updated_at
		FROM users
		WHERE id = $1
		LIMIT 1
	`
	row := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, id)
	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("user not found")
		}
		return nil, apperrors.Internal("failed to find user by id", err)
	}
	return user, nil
}

func (r *userRepository) UpdateRoleAndPassword(ctx context.Context, id uuid.UUID, role, passwordHash string) error {
	const q = `
		UPDATE users
		SET role = $2, password_hash = $3, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id, role, passwordHash)
	if err != nil {
		return apperrors.Internal("failed to update user role", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}
	return nil
}

func (r *userRepository) UpdateName(ctx context.Context, id uuid.UUID, name string) error {
	const q = `
		UPDATE users
		SET name = $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id, name)
	if err != nil {
		return apperrors.Internal("failed to update profile name", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}
	return nil
}

func (r *userRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	const q = `
		UPDATE users
		SET password_hash = $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id, passwordHash)
	if err != nil {
		return apperrors.Internal("failed to update password", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}
	return nil
}

func (r *userRepository) UpdatePasswordAndBumpTokenVersion(ctx context.Context, id uuid.UUID, passwordHash string) error {
	const q = `
		UPDATE users
		SET password_hash = $2, token_version = token_version + 1, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id, passwordHash)
	if err != nil {
		return apperrors.Internal("failed to update password", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("user not found")
	}
	return nil
}

func scanUser(row pgx.Row) (*entity.User, error) {
	var user entity.User
	if err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.TokenVersion,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &user, nil
}
