package service

import (
	"context"
	"testing"
	"time"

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
	now := time.Now().UTC()
	if address.CreatedAt.IsZero() {
		address.CreatedAt = now
	}
	if address.UpdatedAt.IsZero() {
		address.UpdatedAt = address.CreatedAt
	}
	r.items[address.UserID] = append(r.items[address.UserID], *address)
	return nil
}

func (r *memoryAddressRepo) Update(_ context.Context, address *entity.Address) error {
	list := r.items[address.UserID]
	for i := range list {
		if list[i].ID == address.ID {
			address.UpdatedAt = time.Now().UTC()
			list[i] = *address
			r.items[address.UserID] = list
			return nil
		}
	}
	return apperrors.NotFound("shipping address not found")
}

func (r *memoryAddressRepo) Delete(_ context.Context, addressID, userID uuid.UUID) error {
	list := r.items[userID]
	next := make([]entity.Address, 0, len(list))
	found := false
	for _, item := range list {
		if item.ID == addressID {
			found = true
			continue
		}
		next = append(next, item)
	}
	if !found {
		return apperrors.NotFound("shipping address not found")
	}
	r.items[userID] = next
	return nil
}

func (r *memoryAddressRepo) MarkDefault(_ context.Context, addressID, userID uuid.UUID) error {
	list := r.items[userID]
	for i := range list {
		if list[i].ID == addressID {
			list[i].IsDefault = true
			list[i].UpdatedAt = time.Now().UTC()
			r.items[userID] = list
			return nil
		}
	}
	return apperrors.NotFound("shipping address not found")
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

func TestAddressServiceUpdateRejectsForeignAddress(t *testing.T) {
	t.Parallel()

	repo := newMemoryAddressRepo()
	svc := NewAddressService(repo, passthroughTX{})
	ownerID := uuid.New()
	otherID := uuid.New()

	created, err := svc.Create(context.Background(), ownerID, dto.CreateAddressRequest{
		RecipientName: "Ada",
		Phone:         "08123456789",
		StreetAddress: "Jl. Merdeka 1",
		City:          "Jakarta",
		PostalCode:    "10110",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	_, err = svc.Update(context.Background(), otherID, uuid.MustParse(created.ID), dto.UpdateAddressRequest{
		RecipientName: "Intruder",
		Phone:         "08123456700",
		StreetAddress: "Jl. Lain 9",
		City:          "Bandung",
		PostalCode:    "40111",
	})
	if err == nil {
		t.Fatal("expected ownership check to fail")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindNotFound {
		t.Fatalf("expected not found, got %#v", err)
	}
}

func TestAddressServiceDeleteDefaultPromotesOldestRemaining(t *testing.T) {
	t.Parallel()

	repo := newMemoryAddressRepo()
	svc := NewAddressService(repo, passthroughTX{})
	userID := uuid.New()
	oldestID := uuid.New()
	newerID := uuid.New()
	defaultID := uuid.New()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	repo.items[userID] = []entity.Address{
		{ID: oldestID, UserID: userID, RecipientName: "Oldest", Phone: "08111111111", StreetAddress: "Jl. A 1", City: "Jakarta", PostalCode: "10110", IsDefault: false, CreatedAt: base},
		{ID: newerID, UserID: userID, RecipientName: "Newer", Phone: "08122222222", StreetAddress: "Jl. B 2", City: "Jakarta", PostalCode: "10120", IsDefault: false, CreatedAt: base.Add(2 * time.Hour)},
		{ID: defaultID, UserID: userID, RecipientName: "Default", Phone: "08133333333", StreetAddress: "Jl. C 3", City: "Jakarta", PostalCode: "10130", IsDefault: true, CreatedAt: base.Add(time.Hour)},
	}

	if err := svc.Delete(context.Background(), userID, defaultID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	list, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 remaining addresses, got %d", len(list))
	}
	for _, item := range list {
		if item.ID == oldestID.String() && !item.IsDefault {
			t.Fatal("expected oldest remaining address to become default")
		}
		if item.ID == newerID.String() && item.IsDefault {
			t.Fatal("newer address should not become default")
		}
	}
}

func TestAddressServiceSetDefaultClearsPrevious(t *testing.T) {
	t.Parallel()

	repo := newMemoryAddressRepo()
	svc := NewAddressService(repo, passthroughTX{})
	userID := uuid.New()

	first, err := svc.Create(context.Background(), userID, dto.CreateAddressRequest{
		RecipientName: "Ada",
		Phone:         "08123456789",
		StreetAddress: "Jl. Merdeka 1",
		City:          "Jakarta",
		PostalCode:    "10110",
	})
	if err != nil {
		t.Fatalf("create first: %v", err)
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

	updated, err := svc.SetDefault(context.Background(), userID, uuid.MustParse(second.ID))
	if err != nil {
		t.Fatalf("set default: %v", err)
	}
	if !updated.IsDefault {
		t.Fatal("expected selected address to become default")
	}

	list, err := svc.List(context.Background(), userID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	defaults := 0
	for _, item := range list {
		if item.IsDefault {
			defaults++
			if item.ID != second.ID {
				t.Fatalf("unexpected default address %s", item.ID)
			}
		}
		if item.ID == first.ID && item.IsDefault {
			t.Fatal("previous default should have been cleared")
		}
	}
	if defaults != 1 {
		t.Fatalf("expected exactly one default, got %d", defaults)
	}
}

func TestAddressServiceUpdateOwnedAddress(t *testing.T) {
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

	updated, err := svc.Update(context.Background(), userID, uuid.MustParse(created.ID), dto.UpdateAddressRequest{
		RecipientName: "Ada Updated",
		Phone:         "08129876543",
		StreetAddress: "Jl. Thamrin 8",
		City:          "Jakarta",
		PostalCode:    "10310",
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.RecipientName != "Ada Updated" || updated.City != "Jakarta" {
		t.Fatalf("unexpected updated address: %+v", updated)
	}
	if !updated.IsDefault {
		t.Fatal("expected default flag to stay on the only address")
	}
}
