package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// ShippingRateService manages admin shipping fees and default fallback.
type ShippingRateService struct {
	rates repository.ShippingRateRepository
	tx    postgres.TransactionManager
}

func NewShippingRateService(rates repository.ShippingRateRepository, tx postgres.TransactionManager) *ShippingRateService {
	return &ShippingRateService{rates: rates, tx: tx}
}

func (s *ShippingRateService) List(ctx context.Context) ([]dto.ShippingRateResponse, error) {
	rates, err := s.rates.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ShippingRateResponse, 0, len(rates))
	for _, rate := range rates {
		out = append(out, dto.ToShippingRateResponse(rate))
	}
	return out, nil
}

func (s *ShippingRateService) Create(ctx context.Context, req dto.UpsertShippingRateRequest) (*dto.ShippingRateResponse, error) {
	city, fee, err := normalizeShippingRateInput(req)
	if err != nil {
		return nil, err
	}

	var created *entity.ShippingRate
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		makeDefault := req.IsDefault != nil && *req.IsDefault
		if makeDefault {
			if err := s.rates.ClearDefault(txCtx); err != nil {
				return err
			}
		}
		rate := &entity.ShippingRate{
			City:      city,
			Fee:       fee,
			IsDefault: makeDefault,
		}
		if err := s.rates.Create(txCtx, rate); err != nil {
			return err
		}
		created = rate
		return nil
	})
	if err != nil {
		return nil, err
	}
	resp := dto.ToShippingRateResponse(*created)
	return &resp, nil
}

func (s *ShippingRateService) Update(ctx context.Context, id uuid.UUID, req dto.UpsertShippingRateRequest) (*dto.ShippingRateResponse, error) {
	if id == uuid.Nil {
		return nil, apperrors.Validation("shipping rate id is required")
	}
	city, fee, err := normalizeShippingRateInput(req)
	if err != nil {
		return nil, err
	}

	var updated *entity.ShippingRate
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.rates.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		wantDefault := current.IsDefault
		if req.IsDefault != nil {
			wantDefault = *req.IsDefault
		}
		if current.IsDefault && !wantDefault {
			return apperrors.Conflict("assign another default shipping rate before unsetting this one")
		}
		if wantDefault && !current.IsDefault {
			if err := s.rates.ClearDefault(txCtx); err != nil {
				return err
			}
		}
		current.City = city
		current.Fee = fee
		current.IsDefault = wantDefault
		if err := s.rates.Update(txCtx, current); err != nil {
			return err
		}
		updated = current
		return nil
	})
	if err != nil {
		return nil, err
	}
	resp := dto.ToShippingRateResponse(*updated)
	return &resp, nil
}

func (s *ShippingRateService) Delete(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return apperrors.Validation("shipping rate id is required")
	}
	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		current, err := s.rates.GetByIDForUpdate(txCtx, id)
		if err != nil {
			return err
		}
		if current.IsDefault {
			return apperrors.Conflict("default shipping rate cannot be deleted")
		}
		return s.rates.Delete(txCtx, id)
	})
}

func normalizeShippingRateInput(req dto.UpsertShippingRateRequest) (string, int64, error) {
	city := entity.DisplayCity(req.City)
	if !entity.ValidateShippingCity(city) {
		return "", 0, apperrors.Validation("city must be 2 to 100 characters")
	}
	if req.Fee == nil {
		return "", 0, apperrors.Validation("fee is required")
	}
	if !entity.ValidateShippingFee(*req.Fee) {
		return "", 0, apperrors.Validation("fee must be between 0 and 50000000")
	}
	return city, *req.Fee, nil
}
