package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/member/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/member/entity"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryAddressRepo struct {
	items map[uuid.UUID][]entity.Address
}

func newMemoryAddressRepo() *memoryAddressRepo {
	return &memoryAddressRepo{items: make(map[uuid.UUID][]entity.Address)}
}

func (r *memoryAddressRepo) ListByUserID(_ context.Context, userID uuid.UUID) ([]entity.Address, error) {
	out := make([]entity.Address, 0, len(r.items[userID]))
	out = append(out, r.items[userID]...)
	return out, nil
}

func (r *memoryAddressRepo) GetByIDAndUserID(_ context.Context, addressID, userID uuid.UUID) (*entity.Address, error) {
	for i := range r.items[userID] {
		if r.items[userID][i].ID == addressID {
			addr := r.items[userID][i]
			return &addr, nil
		}
	}
	return nil, apperrors.NotFound("shipping address not found")
}

func (r *memoryAddressRepo) Create(_ context.Context, address *entity.Address) error {
	r.items[address.UserID] = append(r.items[address.UserID], *address)
	return nil
}

func (r *memoryAddressRepo) CountByUserID(_ context.Context, userID uuid.UUID) (int, error) {
	return len(r.items[userID]), nil
}

func (r *memoryAddressRepo) ClearDefaultForUser(_ context.Context, userID uuid.UUID) error {
	list := r.items[userID]
	for i := range list {
		list[i].IsDefault = false
	}
	r.items[userID] = list
	return nil
}

type passthroughTX struct{}

func (passthroughTX) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

func TestAddressServiceCreateForcesFirstAddressDefault(t *testing.T) {
	t.Parallel()

	repo := newMemoryAddressRepo()
	svc := NewAddressService(repo, passthroughTX{})
	userID := uuid.New()

	created, err := svc.Create(context.Background(), userID, dto.CreateAddressRequest{
		RecipientName: "Ada",
		Phone:         "08123456789",
		StreetAddress: "Jl. Merdeka 1",
		City:          "Jakarta",
		PostalCode:    "10110",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !created.IsDefault {
		t.Fatal("expected first address to become default")
	}

	falseDefault := false
	second, err := svc.Create(context.Background(), userID, dto.CreateAddressRequest{
		RecipientName: "Ada 2",
		Phone:         "08123456780",
		StreetAddress: "Jl. Sudirman 2",
		City:          "Jakarta",
		PostalCode:    "10120",
		IsDefault:     &falseDefault,
	})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	if second.IsDefault {
		t.Fatal("expected non-default second address when not requested")
	}

	list, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 addresses, got %d", len(list))
	}
}

func TestAddressServiceCreateValidation(t *testing.T) {
	t.Parallel()

	svc := NewAddressService(newMemoryAddressRepo(), passthroughTX{})
	_, err := svc.Create(context.Background(), uuid.New(), dto.CreateAddressRequest{
		RecipientName: " ",
		Phone:         "0812",
		StreetAddress: "Jl",
		City:          "",
		PostalCode:    "",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected validation app error, got %#v", err)
	}
}
