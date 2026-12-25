package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/modules/coupon/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// CouponRepository persists coupons and checkout redemptions.
type CouponRepository interface {
	List(ctx context.Context) ([]entity.Coupon, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Coupon, error)
	GetByCode(ctx context.Context, code string) (*entity.Coupon, error)
	GetByCodeForUpdate(ctx context.Context, code string) (*entity.Coupon, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.Coupon, error)
	Create(ctx context.Context, coupon *entity.Coupon) error
	Update(ctx context.Context, coupon *entity.Coupon) error
	CountRedemptions(ctx context.Context, couponID uuid.UUID) (int64, error)
	CountUserRedemptions(ctx context.Context, couponID, userID uuid.UUID) (int64, error)
	InsertRedemption(ctx context.Context, redemption *entity.Redemption) error
	FindRedemptionByOrderID(ctx context.Context, orderID uuid.UUID) (*entity.Redemption, error)
	DeleteRedemptionByOrderID(ctx context.Context, orderID uuid.UUID) error
}

type couponRepository struct {
	store *postgres.Store
}

func NewCouponRepository(store *postgres.Store) CouponRepository {
	return &couponRepository{store: store}
}

const couponSelect = `
	SELECT id, code, discount_type, discount_value, min_subtotal, max_discount, usage_limit,
	       per_user_limit, starts_at, ends_at, is_active, created_at, updated_at
	FROM coupons
`

func (r *couponRepository) List(ctx context.Context) ([]entity.Coupon, error) {
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, couponSelect+` ORDER BY created_at DESC, code ASC`)
	if err != nil {
		return nil, apperrors.Internal("failed to list coupons", err)
	}
	defer rows.Close()

	out := make([]entity.Coupon, 0)
	for rows.Next() {
		coupon, err := scanCoupon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *coupon)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating coupons", err)
	}
	return out, nil
}

func (r *couponRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Coupon, error) {
	return r.getOne(ctx, couponSelect+` WHERE id = $1 LIMIT 1`, id)
}

func (r *couponRepository) GetByCode(ctx context.Context, code string) (*entity.Coupon, error) {
	return r.getOne(ctx, couponSelect+` WHERE UPPER(code) = $1 LIMIT 1`, entity.NormalizeCode(code))
}

func (r *couponRepository) GetByCodeForUpdate(ctx context.Context, code string) (*entity.Coupon, error) {
	// Serialize quota checks so two checkouts cannot consume the last remaining use.
	return r.getOne(ctx, couponSelect+` WHERE UPPER(code) = $1 LIMIT 1 FOR UPDATE`, entity.NormalizeCode(code))
}

func (r *couponRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.Coupon, error) {
	return r.getOne(ctx, couponSelect+` WHERE id = $1 LIMIT 1 FOR UPDATE`, id)
}

func (r *couponRepository) Create(ctx context.Context, coupon *entity.Coupon) error {
	if coupon.ID == uuid.Nil {
		coupon.ID = uuid.New()
	}
	const q = `
		INSERT INTO coupons (
			id, code, discount_type, discount_value, min_subtotal, max_discount, usage_limit,
			per_user_limit, starts_at, ends_at, is_active
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING created_at, updated_at
	`
	err := r.store.QuerierFromContext(ctx).QueryRow(
		ctx, q,
		coupon.ID, coupon.Code, coupon.DiscountType, coupon.DiscountValue, coupon.MinSubtotal,
		coupon.MaxDiscount, coupon.UsageLimit, coupon.PerUserLimit, coupon.StartsAt, coupon.EndsAt, coupon.IsActive,
	).Scan(&coupon.CreatedAt, &coupon.UpdatedAt)
	if err != nil {
		return mapCouponWriteError(err, "failed to create coupon")
	}
	return nil
}

func (r *couponRepository) Update(ctx context.Context, coupon *entity.Coupon) error {
	const q = `
		UPDATE coupons
		SET code = $2,
		    discount_type = $3,
		    discount_value = $4,
		    min_subtotal = $5,
		    max_discount = $6,
		    usage_limit = $7,
		    per_user_limit = $8,
		    starts_at = $9,
		    ends_at = $10,
		    is_active = $11,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING created_at, updated_at
	`
	err := r.store.QuerierFromContext(ctx).QueryRow(
		ctx, q,
		coupon.ID, coupon.Code, coupon.DiscountType, coupon.DiscountValue, coupon.MinSubtotal,
		coupon.MaxDiscount, coupon.UsageLimit, coupon.PerUserLimit, coupon.StartsAt, coupon.EndsAt, coupon.IsActive,
	).Scan(&coupon.CreatedAt, &coupon.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.NotFound("coupon not found")
		}
		return mapCouponWriteError(err, "failed to update coupon")
	}
	return nil
}

func (r *couponRepository) CountRedemptions(ctx context.Context, couponID uuid.UUID) (int64, error) {
	var total int64
	err := r.store.QuerierFromContext(ctx).QueryRow(
		ctx, `SELECT COUNT(*) FROM coupon_redemptions WHERE coupon_id = $1`, couponID,
	).Scan(&total)
	if err != nil {
		return 0, apperrors.Internal("failed to count coupon redemptions", err)
	}
	return total, nil
}

func (r *couponRepository) CountUserRedemptions(ctx context.Context, couponID, userID uuid.UUID) (int64, error) {
	var total int64
	err := r.store.QuerierFromContext(ctx).QueryRow(
		ctx, `SELECT COUNT(*) FROM coupon_redemptions WHERE coupon_id = $1 AND user_id = $2`, couponID, userID,
	).Scan(&total)
	if err != nil {
		return 0, apperrors.Internal("failed to count member coupon redemptions", err)
	}
	return total, nil
}

func (r *couponRepository) InsertRedemption(ctx context.Context, redemption *entity.Redemption) error {
	if redemption.ID == uuid.Nil {
		redemption.ID = uuid.New()
	}
	if redemption.CreatedAt.IsZero() {
		redemption.CreatedAt = time.Now().UTC()
	}
	const q = `
		INSERT INTO coupon_redemptions (id, coupon_id, user_id, order_id, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, q, redemption.ID, redemption.CouponID, redemption.UserID, redemption.OrderID, redemption.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.Conflict("coupon already redeemed for this order")
		}
		return apperrors.Internal("failed to record coupon redemption", err)
	}
	return nil
}

func (r *couponRepository) FindRedemptionByOrderID(ctx context.Context, orderID uuid.UUID) (*entity.Redemption, error) {
	var redemption entity.Redemption
	err := r.store.QuerierFromContext(ctx).QueryRow(
		ctx,
		`SELECT id, coupon_id, user_id, order_id, created_at FROM coupon_redemptions WHERE order_id = $1 LIMIT 1`,
		orderID,
	).Scan(&redemption.ID, &redemption.CouponID, &redemption.UserID, &redemption.OrderID, &redemption.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, apperrors.Internal("failed to find coupon redemption", err)
	}
	return &redemption, nil
}

func (r *couponRepository) DeleteRedemptionByOrderID(ctx context.Context, orderID uuid.UUID) error {
	_, err := r.store.QuerierFromContext(ctx).Exec(
		ctx, `DELETE FROM coupon_redemptions WHERE order_id = $1`, orderID,
	)
	if err != nil {
		return apperrors.Internal("failed to restore coupon redemption", err)
	}
	return nil
}

func (r *couponRepository) getOne(ctx context.Context, query string, arg any) (*entity.Coupon, error) {
	coupon, err := scanCoupon(r.store.QuerierFromContext(ctx).QueryRow(ctx, query, arg))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("coupon not found")
		}
		return nil, err
	}
	return coupon, nil
}

type couponScanner interface {
	Scan(dest ...any) error
}

func scanCoupon(scanner couponScanner) (*entity.Coupon, error) {
	var coupon entity.Coupon
	if err := scanner.Scan(
		&coupon.ID,
		&coupon.Code,
		&coupon.DiscountType,
		&coupon.DiscountValue,
		&coupon.MinSubtotal,
		&coupon.MaxDiscount,
		&coupon.UsageLimit,
		&coupon.PerUserLimit,
		&coupon.StartsAt,
		&coupon.EndsAt,
		&coupon.IsActive,
		&coupon.CreatedAt,
		&coupon.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, apperrors.Internal("failed to scan coupon", err)
	}
	return &coupon, nil
}

func mapCouponWriteError(err error, fallback string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return apperrors.Conflict("coupon code already exists")
	}
	return apperrors.Internal(fallback, err)
}
