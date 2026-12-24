package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// PasswordResetRepository persists hashed one-time password reset tokens.
type PasswordResetRepository interface {
	Create(ctx context.Context, token *entity.PasswordResetToken) error
	FindByHash(ctx context.Context, tokenHash string) (*entity.PasswordResetToken, error)
	FindByHashForUpdate(ctx context.Context, tokenHash string) (*entity.PasswordResetToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID, usedAt time.Time) error
	InvalidateActiveByUserID(ctx context.Context, userID uuid.UUID, usedAt time.Time) error
}

type passwordResetRepository struct {
	store *postgres.Store
}

func NewPasswordResetRepository(store *postgres.Store) PasswordResetRepository {
	return &passwordResetRepository{store: store}
}

func (r *passwordResetRepository) Create(ctx context.Context, token *entity.PasswordResetToken) error {
	const q = `
		INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	if token.CreatedAt.IsZero() {
		token.CreatedAt = time.Now().UTC()
	}
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx,
		q,
		token.ID,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
		token.CreatedAt,
	)
	if err != nil {
		return apperrors.Internal("failed to store password reset token", err)
	}
	return nil
}

func (r *passwordResetRepository) FindByHash(ctx context.Context, tokenHash string) (*entity.PasswordResetToken, error) {
	return r.findByHash(ctx, tokenHash, false)
}

func (r *passwordResetRepository) FindByHashForUpdate(ctx context.Context, tokenHash string) (*entity.PasswordResetToken, error) {
	return r.findByHash(ctx, tokenHash, true)
}

func (r *passwordResetRepository) findByHash(ctx context.Context, tokenHash string, forUpdate bool) (*entity.PasswordResetToken, error) {
	q := `
		SELECT id, user_id, token_hash, expires_at, used_at, created_at
		FROM password_reset_tokens
		WHERE token_hash = $1
		LIMIT 1
	`
	if forUpdate {
		q += ` FOR UPDATE`
	}
	row := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, tokenHash)
	token, err := scanPasswordResetToken(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("reset token not found")
		}
		return nil, apperrors.Internal("failed to find password reset token", err)
	}
	return token, nil
}

func (r *passwordResetRepository) MarkUsed(ctx context.Context, id uuid.UUID, usedAt time.Time) error {
	const q = `
		UPDATE password_reset_tokens
		SET used_at = $2
		WHERE id = $1 AND used_at IS NULL
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, id, usedAt)
	if err != nil {
		return apperrors.Internal("failed to mark password reset token used", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.Validation("reset token is invalid or expired")
	}
	return nil
}

func (r *passwordResetRepository) InvalidateActiveByUserID(ctx context.Context, userID uuid.UUID, usedAt time.Time) error {
	const q = `
		UPDATE password_reset_tokens
		SET used_at = $2
		WHERE user_id = $1 AND used_at IS NULL
	`
	_, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, userID, usedAt)
	if err != nil {
		return apperrors.Internal("failed to invalidate password reset tokens", err)
	}
	return nil
}

func scanPasswordResetToken(row pgx.Row) (*entity.PasswordResetToken, error) {
	var token entity.PasswordResetToken
	if err := row.Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.UsedAt,
		&token.CreatedAt,
	); err != nil {
		return nil, err
	}
	return &token, nil
}
