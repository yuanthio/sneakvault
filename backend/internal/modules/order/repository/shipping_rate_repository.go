package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ShippingRateRepository persists store shipping fees.
type ShippingRateRepository interface {
	List(ctx context.Context) ([]entity.ShippingRate, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.ShippingRate, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.ShippingRate, error)
	FindByCity(ctx context.Context, city string) (*entity.ShippingRate, error)
	GetDefault(ctx context.Context) (*entity.ShippingRate, error)
	Create(ctx context.Context, rate *entity.ShippingRate) error
	Update(ctx context.Context, rate *entity.ShippingRate) error
	Delete(ctx context.Context, id uuid.UUID) error
	ClearDefault(ctx context.Context) error
	ResolveFee(ctx context.Context, city string) (int64, error)
}

type shippingRateRepository struct {
	store *postgres.Store
}

func NewShippingRateRepository(store *postgres.Store) ShippingRateRepository {
	return &shippingRateRepository{store: store}
}

const shippingRateColumns = `id, city, fee, is_default, created_at, updated_at`

func (r *shippingRateRepository) List(ctx context.Context) ([]entity.ShippingRate, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, `
		SELECT `+shippingRateColumns+`
		FROM shipping_rates
		ORDER BY is_default DESC, LOWER(city) ASC, id ASC
	`)
	if err != nil {
		return nil, apperrors.Internal("failed to list shipping rates", err)
	}
	defer rows.Close()

	rates := make([]entity.ShippingRate, 0)
	for rows.Next() {
		rate, err := scanShippingRate(rows)
		if err != nil {
			return nil, err
		}
		rates = append(rates, *rate)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating shipping rates", err)
	}
	return rates, nil
}

func (r *shippingRateRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.ShippingRate, error) {
	return r.getOne(ctx, `SELECT `+shippingRateColumns+` FROM shipping_rates WHERE id = $1`, id)
}

func (r *shippingRateRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.ShippingRate, error) {
	return r.getOne(ctx, `SELECT `+shippingRateColumns+` FROM shipping_rates WHERE id = $1 FOR UPDATE`, id)
}

func (r *shippingRateRepository) FindByCity(ctx context.Context, city string) (*entity.ShippingRate, error) {
	rate, err := r.getOne(ctx, `
		SELECT `+shippingRateColumns+`
		FROM shipping_rates
		WHERE LOWER(REGEXP_REPLACE(BTRIM(city), '\s+', ' ', 'g')) = $1
		LIMIT 1
	`, entity.CityKey(city))
	if err != nil {
		if appErr, ok := apperrors.AsAppError(err); ok && appErr.Kind == apperrors.KindNotFound {
			return nil, nil
		}
		return nil, err
	}
	return rate, nil
}

func (r *shippingRateRepository) GetDefault(ctx context.Context) (*entity.ShippingRate, error) {
	return r.getOne(ctx, `
		SELECT `+shippingRateColumns+`
		FROM shipping_rates
		WHERE is_default = TRUE
		LIMIT 1
	`)
}

func (r *shippingRateRepository) ResolveFee(ctx context.Context, city string) (int64, error) {
	matched, err := r.FindByCity(ctx, city)
	if err != nil {
		return 0, err
	}
	if matched != nil {
		return matched.Fee, nil
	}
	fallback, err := r.GetDefault(ctx)
	if err != nil {
		return 0, err
	}
	return fallback.Fee, nil
}

func (r *shippingRateRepository) Create(ctx context.Context, rate *entity.ShippingRate) error {
	if rate.ID == uuid.Nil {
		rate.ID = uuid.New()
	}
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `
		INSERT INTO shipping_rates (id, city, fee, is_default)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at
	`, rate.ID, rate.City, rate.Fee, rate.IsDefault).Scan(&rate.CreatedAt, &rate.UpdatedAt)
	if err != nil {
		return mapShippingRateWriteError(err, "failed to create shipping rate")
	}
	return nil
}

func (r *shippingRateRepository) Update(ctx context.Context, rate *entity.ShippingRate) error {
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, `
		UPDATE shipping_rates
		SET city = $2, fee = $3, is_default = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING created_at, updated_at
	`, rate.ID, rate.City, rate.Fee, rate.IsDefault).Scan(&rate.CreatedAt, &rate.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("shipping rate not found")
		}
		return mapShippingRateWriteError(err, "failed to update shipping rate")
	}
	return nil
}

func (r *shippingRateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, `DELETE FROM shipping_rates WHERE id = $1`, id)
	if err != nil {
		return apperrors.Internal("failed to delete shipping rate", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("shipping rate not found")
	}
	return nil
}

func (r *shippingRateRepository) ClearDefault(ctx context.Context) error {
	_, err := r.store.QuerierFromContext(ctx).Exec(ctx, `
		UPDATE shipping_rates
		SET is_default = FALSE, updated_at = NOW()
		WHERE is_default = TRUE
	`)
	if err != nil {
		return apperrors.Internal("failed to clear default shipping rate", err)
	}
	return nil
}

func (r *shippingRateRepository) getOne(ctx context.Context, query string, args ...any) (*entity.ShippingRate, error) {
	rate, err := scanShippingRate(r.store.QuerierFromContext(ctx).QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("shipping rate not found")
		}
		return nil, err
	}
	return rate, nil
}

type shippingRateScanner interface {
	Scan(dest ...any) error
}

func scanShippingRate(scanner shippingRateScanner) (*entity.ShippingRate, error) {
	var rate entity.ShippingRate
	if err := scanner.Scan(
		&rate.ID,
		&rate.City,
		&rate.Fee,
		&rate.IsDefault,
		&rate.CreatedAt,
		&rate.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, apperrors.Internal("failed to scan shipping rate", err)
	}
	return &rate, nil
}

func mapShippingRateWriteError(err error, fallback string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return apperrors.Conflict("shipping rate city or default already exists")
	}
	return apperrors.Internal(fallback, err)
}
