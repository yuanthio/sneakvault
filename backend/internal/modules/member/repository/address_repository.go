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

// AddressRepository persists shipping addresses.
type AddressRepository interface {
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]entity.Address, error)
	GetByIDAndUserID(ctx context.Context, addressID, userID uuid.UUID) (*entity.Address, error)
	Create(ctx context.Context, address *entity.Address) error
	Update(ctx context.Context, address *entity.Address) error
	Delete(ctx context.Context, addressID, userID uuid.UUID) error
	MarkDefault(ctx context.Context, addressID, userID uuid.UUID) error
	CountByUserID(ctx context.Context, userID uuid.UUID) (int, error)
	ClearDefaultForUser(ctx context.Context, userID uuid.UUID) error
}

type addressRepository struct {
	store *postgres.Store
}

func NewAddressRepository(store *postgres.Store) AddressRepository {
	return &addressRepository{store: store}
}

func (r *addressRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]entity.Address, error) {
	const q = `
		SELECT id, user_id, recipient_name, phone, street_address, city, postal_code, is_default, created_at, updated_at
		FROM addresses
		WHERE user_id = $1
		ORDER BY is_default DESC, created_at DESC
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, userID)
	if err != nil {
		return nil, apperrors.Internal("failed to list addresses", err)
	}
	defer rows.Close()

	addresses := make([]entity.Address, 0)
	for rows.Next() {
		var address entity.Address
		if err := rows.Scan(
			&address.ID,
			&address.UserID,
			&address.RecipientName,
			&address.Phone,
			&address.StreetAddress,
			&address.City,
			&address.PostalCode,
			&address.IsDefault,
			&address.CreatedAt,
			&address.UpdatedAt,
		); err != nil {
			return nil, apperrors.Internal("failed to scan address", err)
		}
		addresses = append(addresses, address)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating addresses", err)
	}
	return addresses, nil
}

func (r *addressRepository) GetByIDAndUserID(ctx context.Context, addressID, userID uuid.UUID) (*entity.Address, error) {
	const q = `
		SELECT id, user_id, recipient_name, phone, street_address, city, postal_code, is_default, created_at, updated_at
		FROM addresses
		WHERE id = $1 AND user_id = $2
		LIMIT 1
	`
	var address entity.Address
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, addressID, userID).Scan(
		&address.ID,
		&address.UserID,
		&address.RecipientName,
		&address.Phone,
		&address.StreetAddress,
		&address.City,
		&address.PostalCode,
		&address.IsDefault,
		&address.CreatedAt,
		&address.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("shipping address not found")
		}
		return nil, apperrors.Internal("failed to get shipping address", err)
	}
	return &address, nil
}

func (r *addressRepository) Create(ctx context.Context, address *entity.Address) error {
	const q = `
		INSERT INTO addresses (
			id, user_id, recipient_name, phone, street_address, city, postal_code, is_default, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	now := time.Now().UTC()
	if address.ID == uuid.Nil {
		address.ID = uuid.New()
	}
	address.CreatedAt = now
	address.UpdatedAt = now

	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx,
		q,
		address.ID,
		address.UserID,
		address.RecipientName,
		address.Phone,
		address.StreetAddress,
		address.City,
		address.PostalCode,
		address.IsDefault,
		address.CreatedAt,
		address.UpdatedAt,
	)
	if err != nil {
		return apperrors.Internal("failed to create address", err)
	}
	return nil
}

func (r *addressRepository) Update(ctx context.Context, address *entity.Address) error {
	const q = `
		UPDATE addresses
		SET recipient_name = $3,
		    phone = $4,
		    street_address = $5,
		    city = $6,
		    postal_code = $7,
		    is_default = $8,
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $2
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(
		ctx,
		q,
		address.ID,
		address.UserID,
		address.RecipientName,
		address.Phone,
		address.StreetAddress,
		address.City,
		address.PostalCode,
		address.IsDefault,
	)
	if err != nil {
		return apperrors.Internal("failed to update address", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("shipping address not found")
	}
	address.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *addressRepository) Delete(ctx context.Context, addressID, userID uuid.UUID) error {
	const q = `DELETE FROM addresses WHERE id = $1 AND user_id = $2`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, addressID, userID)
	if err != nil {
		return apperrors.Internal("failed to delete address", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("shipping address not found")
	}
	return nil
}

func (r *addressRepository) MarkDefault(ctx context.Context, addressID, userID uuid.UUID) error {
	const q = `
		UPDATE addresses
		SET is_default = TRUE, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, addressID, userID)
	if err != nil {
		return apperrors.Internal("failed to mark default address", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("shipping address not found")
	}
	return nil
}

func (r *addressRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int, error) {
	const q = `SELECT COUNT(*) FROM addresses WHERE user_id = $1`
	var count int
	if err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, userID).Scan(&count); err != nil {
		return 0, apperrors.Internal("failed to count addresses", err)
	}
	return count, nil
}

func (r *addressRepository) ClearDefaultForUser(ctx context.Context, userID uuid.UUID) error {
	const q = `UPDATE addresses SET is_default = FALSE WHERE user_id = $1 AND is_default = TRUE`
	if _, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, userID); err != nil {
		return apperrors.Internal("failed to clear default address", err)
	}
	return nil
}
