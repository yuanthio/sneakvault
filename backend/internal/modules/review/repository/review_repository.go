package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/yuanthio/sneakvault/backend/internal/modules/review/entity"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ReviewRepository persists product reviews.
type ReviewRepository interface {
	HasReview(ctx context.Context, userID, productID uuid.UUID) (bool, error)
	Create(ctx context.Context, review *entity.Review) error
	FindByID(ctx context.Context, reviewID uuid.UUID) (*entity.Review, error)
	FindOwnedByID(ctx context.Context, reviewID, userID uuid.UUID) (*entity.Review, error)
	ListByUserID(ctx context.Context, userID uuid.UUID, productID *uuid.UUID, limit, offset int) ([]entity.Review, int64, error)
	UpdateOwned(ctx context.Context, reviewID, userID uuid.UUID, rating int, comment string) (*entity.Review, error)
	DeleteOwnedVisible(ctx context.Context, reviewID, userID uuid.UUID) error
	ListVisibleByProductID(ctx context.Context, productID uuid.UUID, limit, offset int) ([]entity.Review, int64, float64, error)
	ListAdmin(ctx context.Context, limit, offset int) ([]entity.Review, int64, error)
	SetHidden(ctx context.Context, reviewID uuid.UUID, hidden bool) (*entity.Review, error)
}

type reviewRepository struct {
	store *postgres.Store
}

func NewReviewRepository(store *postgres.Store) ReviewRepository {
	return &reviewRepository{store: store}
}

const reviewSelect = `
	SELECT r.id, r.user_id, r.product_id, r.order_id, r.rating, r.comment, r.is_hidden,
	       u.name, p.name, p.slug, r.created_at, r.updated_at
	FROM product_reviews r
	INNER JOIN users u ON u.id = r.user_id
	INNER JOIN products p ON p.id = r.product_id
`

func (r *reviewRepository) HasReview(ctx context.Context, userID, productID uuid.UUID) (bool, error) {
	const q = `SELECT 1 FROM product_reviews WHERE user_id = $1 AND product_id = $2 LIMIT 1`
	var marker int
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, userID, productID).Scan(&marker)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, apperrors.Internal("failed to check existing review", err)
	}
	return true, nil
}

func (r *reviewRepository) Create(ctx context.Context, review *entity.Review) error {
	if review.ID == uuid.Nil {
		review.ID = uuid.New()
	}
	const q = `
		INSERT INTO product_reviews (id, user_id, product_id, order_id, rating, comment)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`
	err := r.store.QuerierFromContext(ctx).QueryRow(
		ctx, q,
		review.ID, review.UserID, review.ProductID, review.OrderID, review.Rating, review.Comment,
	).Scan(&review.CreatedAt, &review.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.Conflict("you already reviewed this product")
		}
		return apperrors.Internal("failed to create review", err)
	}
	return nil
}

func (r *reviewRepository) FindByID(ctx context.Context, reviewID uuid.UUID) (*entity.Review, error) {
	review, err := scanReview(r.store.QuerierFromContext(ctx).QueryRow(ctx, reviewSelect+` WHERE r.id = $1`, reviewID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("review not found")
		}
		return nil, apperrors.Internal("failed to find review", err)
	}
	return &review, nil
}

func (r *reviewRepository) FindOwnedByID(ctx context.Context, reviewID, userID uuid.UUID) (*entity.Review, error) {
	review, err := scanReview(r.store.QuerierFromContext(ctx).QueryRow(
		ctx, reviewSelect+` WHERE r.id = $1 AND r.user_id = $2`, reviewID, userID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("review not found")
		}
		return nil, apperrors.Internal("failed to find review", err)
	}
	return &review, nil
}

func (r *reviewRepository) ListByUserID(
	ctx context.Context,
	userID uuid.UUID,
	productID *uuid.UUID,
	limit, offset int,
) ([]entity.Review, int64, error) {
	querier := r.store.QuerierFromContext(ctx)

	var total int64
	var rows pgx.Rows
	var err error
	if productID == nil {
		if err = querier.QueryRow(ctx, `SELECT COUNT(*) FROM product_reviews WHERE user_id = $1`, userID).Scan(&total); err != nil {
			return nil, 0, apperrors.Internal("failed to count member reviews", err)
		}
		rows, err = querier.Query(ctx, reviewSelect+`
			WHERE r.user_id = $1
			ORDER BY r.created_at DESC, r.id DESC
			LIMIT $2 OFFSET $3
		`, userID, limit, offset)
	} else {
		if err = querier.QueryRow(
			ctx,
			`SELECT COUNT(*) FROM product_reviews WHERE user_id = $1 AND product_id = $2`,
			userID, *productID,
		).Scan(&total); err != nil {
			return nil, 0, apperrors.Internal("failed to count member reviews", err)
		}
		rows, err = querier.Query(ctx, reviewSelect+`
			WHERE r.user_id = $1 AND r.product_id = $2
			ORDER BY r.created_at DESC, r.id DESC
			LIMIT $3 OFFSET $4
		`, userID, *productID, limit, offset)
	}
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list member reviews", err)
	}
	defer rows.Close()

	items, err := scanReviews(rows)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *reviewRepository) UpdateOwned(
	ctx context.Context,
	reviewID, userID uuid.UUID,
	rating int,
	comment string,
) (*entity.Review, error) {
	const q = `
		UPDATE product_reviews
		SET rating = $3, comment = $4, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, product_id, order_id, rating, comment, is_hidden, created_at, updated_at
	`
	var review entity.Review
	err := r.store.QuerierFromContext(ctx).QueryRow(ctx, q, reviewID, userID, rating, comment).Scan(
		&review.ID, &review.UserID, &review.ProductID, &review.OrderID,
		&review.Rating, &review.Comment, &review.IsHidden, &review.CreatedAt, &review.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.NotFound("review not found")
		}
		return nil, apperrors.Internal("failed to update review", err)
	}
	return &review, nil
}

func (r *reviewRepository) DeleteOwnedVisible(ctx context.Context, reviewID, userID uuid.UUID) error {
	const q = `DELETE FROM product_reviews WHERE id = $1 AND user_id = $2 AND is_hidden = FALSE`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, reviewID, userID)
	if err != nil {
		return apperrors.Internal("failed to delete review", err)
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("review not found")
	}
	return nil
}

func (r *reviewRepository) ListVisibleByProductID(
	ctx context.Context,
	productID uuid.UUID,
	limit, offset int,
) ([]entity.Review, int64, float64, error) {
	// One statement keeps the public average and page on the same visibility snapshot.
	const q = `
		WITH visible AS (
			SELECT r.id, r.user_id, r.product_id, r.order_id, r.rating, r.comment, r.is_hidden,
			       u.name AS member_name, p.name AS product_name, p.slug AS product_slug,
			       r.created_at, r.updated_at
			FROM product_reviews r
			INNER JOIN users u ON u.id = r.user_id
			INNER JOIN products p ON p.id = r.product_id
			WHERE r.product_id = $1 AND r.is_hidden = FALSE
		),
		summary AS (
			SELECT COUNT(*)::bigint AS total, COALESCE(AVG(rating), 0)::float8 AS average
			FROM visible
		)
		SELECT s.total, s.average,
		       v.id, v.user_id, v.product_id, v.order_id, v.rating, v.comment, v.is_hidden,
		       v.member_name, v.product_name, v.product_slug, v.created_at, v.updated_at
		FROM summary s
		LEFT JOIN (
			SELECT * FROM visible
			ORDER BY created_at DESC, id DESC
			LIMIT $2 OFFSET $3
		) v ON TRUE
	`
	rows, err := r.store.QuerierFromContext(ctx).Query(ctx, q, productID, limit, offset)
	if err != nil {
		return nil, 0, 0, apperrors.Internal("failed to list reviews", err)
	}
	defer rows.Close()

	items := make([]entity.Review, 0)
	var total int64
	var average float64
	for rows.Next() {
		var review entity.Review
		var id, userID, reviewProductID, orderID *uuid.UUID
		var rating *int
		var comment, memberName, productName, productSlug *string
		var hidden *bool
		var createdAt, updatedAt *time.Time
		if err := rows.Scan(
			&total, &average,
			&id, &userID, &reviewProductID, &orderID, &rating, &comment, &hidden,
			&memberName, &productName, &productSlug, &createdAt, &updatedAt,
		); err != nil {
			return nil, 0, 0, apperrors.Internal("failed to scan review", err)
		}
		if id == nil {
			continue
		}
		review.ID = *id
		review.UserID = *userID
		review.ProductID = *reviewProductID
		review.OrderID = *orderID
		review.Rating = *rating
		review.Comment = derefString(comment)
		review.IsHidden = hidden != nil && *hidden
		review.MemberName = derefString(memberName)
		review.ProductName = derefString(productName)
		review.ProductSlug = derefString(productSlug)
		if createdAt != nil {
			review.CreatedAt = *createdAt
		}
		if updatedAt != nil {
			review.UpdatedAt = *updatedAt
		}
		items = append(items, review)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, apperrors.Internal("failed while iterating reviews", err)
	}
	return items, total, average, nil
}

func (r *reviewRepository) ListAdmin(ctx context.Context, limit, offset int) ([]entity.Review, int64, error) {
	querier := r.store.QuerierFromContext(ctx)

	var total int64
	if err := querier.QueryRow(ctx, `SELECT COUNT(*) FROM product_reviews`).Scan(&total); err != nil {
		return nil, 0, apperrors.Internal("failed to count reviews", err)
	}

	rows, err := querier.Query(ctx, reviewSelect+`
		ORDER BY r.created_at DESC, r.id DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, apperrors.Internal("failed to list admin reviews", err)
	}
	defer rows.Close()

	items, err := scanReviews(rows)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *reviewRepository) SetHidden(ctx context.Context, reviewID uuid.UUID, hidden bool) (*entity.Review, error) {
	const q = `
		UPDATE product_reviews
		SET is_hidden = $2, updated_at = NOW()
		WHERE id = $1
	`
	tag, err := r.store.QuerierFromContext(ctx).Exec(ctx, q, reviewID, hidden)
	if err != nil {
		return nil, apperrors.Internal("failed to update review visibility", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, apperrors.NotFound("review not found")
	}
	return r.FindByID(ctx, reviewID)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanReview(row rowScanner) (entity.Review, error) {
	var review entity.Review
	err := row.Scan(
		&review.ID, &review.UserID, &review.ProductID, &review.OrderID,
		&review.Rating, &review.Comment, &review.IsHidden,
		&review.MemberName, &review.ProductName, &review.ProductSlug,
		&review.CreatedAt, &review.UpdatedAt,
	)
	return review, err
}

func scanReviews(rows pgx.Rows) ([]entity.Review, error) {
	items := make([]entity.Review, 0)
	for rows.Next() {
		review, err := scanReview(rows)
		if err != nil {
			return nil, apperrors.Internal("failed to scan review", err)
		}
		items = append(items, review)
	}
	if err := rows.Err(); err != nil {
		return nil, apperrors.Internal("failed while iterating reviews", err)
	}
	return items, nil
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
