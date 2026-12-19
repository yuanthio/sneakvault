package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/repository"
	"github.com/yuanthio/sneakvault/backend/internal/platform/postgres"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

// AddressService manages member shipping addresses with ownership checks.
type AddressService struct {
	addresses repository.AddressRepository
	tx        postgres.TransactionManager
}

func NewAddressService(addresses repository.AddressRepository, tx postgres.TransactionManager) *AddressService {
	return &AddressService{addresses: addresses, tx: tx}
}

func (s *AddressService) List(ctx context.Context, userID uuid.UUID) ([]dto.AddressResponse, error) {
	items, err := s.addresses.ListByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.AddressResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toAddressResponse(item))
	}
	return out, nil
}

func (s *AddressService) Create(ctx context.Context, userID uuid.UUID, req dto.CreateAddressRequest) (*dto.AddressResponse, error) {
	recipient := strings.TrimSpace(req.RecipientName)
	phone := strings.TrimSpace(req.Phone)
	street := strings.TrimSpace(req.StreetAddress)
	city := strings.TrimSpace(req.City)
	postal := strings.TrimSpace(req.PostalCode)
	if recipient == "" || phone == "" || street == "" || city == "" || postal == "" {
		return nil, apperrors.Validation("all address fields are required")
	}

	count, err := s.addresses.CountByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	isDefault := count == 0
	if req.IsDefault != nil {
		isDefault = *req.IsDefault || count == 0
	}

	address := &entity.Address{
		ID:            uuid.New(),
		UserID:        userID,
		RecipientName: recipient,
		Phone:         phone,
		StreetAddress: street,
		City:          city,
		PostalCode:    postal,
		IsDefault:     isDefault,
	}

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if address.IsDefault {
			if err := s.addresses.ClearDefaultForUser(txCtx, userID); err != nil {
				return err
			}
		}
		return s.addresses.Create(txCtx, address)
	})
	if err != nil {
		return nil, err
	}

	resp := toAddressResponse(*address)
	return &resp, nil
}

func (s *AddressService) Update(ctx context.Context, userID, addressID uuid.UUID, req dto.UpdateAddressRequest) (*dto.AddressResponse, error) {
	current, err := s.addresses.GetByIDAndUserID(ctx, addressID, userID)
	if err != nil {
		return nil, err
	}

	recipient := strings.TrimSpace(req.RecipientName)
	phone := strings.TrimSpace(req.Phone)
	street := strings.TrimSpace(req.StreetAddress)
	city := strings.TrimSpace(req.City)
	postal := strings.TrimSpace(req.PostalCode)
	if recipient == "" || phone == "" || street == "" || city == "" || postal == "" {
		return nil, apperrors.Validation("all address fields are required")
	}

	nextDefault := current.IsDefault
	if req.IsDefault != nil {
		nextDefault = *req.IsDefault
	}

	updated := *current
	updated.RecipientName = recipient
	updated.Phone = phone
	updated.StreetAddress = street
	updated.City = city
	updated.PostalCode = postal
	updated.IsDefault = nextDefault

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if nextDefault {
			if err := s.addresses.ClearDefaultForUser(txCtx, userID); err != nil {
				return err
			}
			updated.IsDefault = true
		}
		if err := s.addresses.Update(txCtx, &updated); err != nil {
			return err
		}
		if current.IsDefault && !nextDefault {
			return s.promoteOldestDefault(txCtx, userID, addressID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	fresh, err := s.addresses.GetByIDAndUserID(ctx, addressID, userID)
	if err != nil {
		return nil, err
	}
	resp := toAddressResponse(*fresh)
	return &resp, nil
}

func (s *AddressService) Delete(ctx context.Context, userID, addressID uuid.UUID) error {
	current, err := s.addresses.GetByIDAndUserID(ctx, addressID, userID)
	if err != nil {
		return err
	}

	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.addresses.Delete(txCtx, addressID, userID); err != nil {
			return err
		}
		if !current.IsDefault {
			return nil
		}
		return s.promoteOldestDefault(txCtx, userID, uuid.Nil)
	})
}

func (s *AddressService) SetDefault(ctx context.Context, userID, addressID uuid.UUID) (*dto.AddressResponse, error) {
	if _, err := s.addresses.GetByIDAndUserID(ctx, addressID, userID); err != nil {
		return nil, err
	}

	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.addresses.ClearDefaultForUser(txCtx, userID); err != nil {
			return err
		}
		return s.addresses.MarkDefault(txCtx, addressID, userID)
	})
	if err != nil {
		return nil, err
	}

	fresh, err := s.addresses.GetByIDAndUserID(ctx, addressID, userID)
	if err != nil {
		return nil, err
	}
	resp := toAddressResponse(*fresh)
	return &resp, nil
}

func (s *AddressService) promoteOldestDefault(ctx context.Context, userID, excludeID uuid.UUID) error {
	items, err := s.addresses.ListByUserID(ctx, userID)
	if err != nil {
		return err
	}
	var oldest *entity.Address
	for i := range items {
		if items[i].ID == excludeID {
			continue
		}
		if oldest == nil || items[i].CreatedAt.Before(oldest.CreatedAt) {
			candidate := items[i]
			oldest = &candidate
		}
	}
	if oldest == nil {
		if excludeID == uuid.Nil {
			return nil
		}
		// Keep the only remaining address as default so a member never has addresses without one.
		return s.addresses.MarkDefault(ctx, excludeID, userID)
	}
	if err := s.addresses.ClearDefaultForUser(ctx, userID); err != nil {
		return err
	}
	return s.addresses.MarkDefault(ctx, oldest.ID, userID)
}

func toAddressResponse(address entity.Address) dto.AddressResponse {
	updatedAt := address.UpdatedAt
	if updatedAt.IsZero() {
		updatedAt = address.CreatedAt
	}
	return dto.AddressResponse{
		ID:            address.ID.String(),
		RecipientName: address.RecipientName,
		Phone:         address.Phone,
		StreetAddress: address.StreetAddress,
		City:          address.City,
		PostalCode:    address.PostalCode,
		IsDefault:     address.IsDefault,
		CreatedAt:     address.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     updatedAt.UTC().Format(time.RFC3339),
	}
}
