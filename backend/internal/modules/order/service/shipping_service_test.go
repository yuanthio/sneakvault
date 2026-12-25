package service

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/yuanthio/sneakvault/backend/internal/modules/order/dto"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/entity"
	"github.com/yuanthio/sneakvault/backend/internal/modules/order/repository"
	apperrors "github.com/yuanthio/sneakvault/backend/internal/shared/errors"
)

type memoryShippingRates struct {
	rates map[uuid.UUID]*entity.ShippingRate
}

func newMemoryShippingRates() *memoryShippingRates {
	store := &memoryShippingRates{rates: make(map[uuid.UUID]*entity.ShippingRate)}
	id := uuid.New()
	store.rates[id] = &entity.ShippingRate{ID: id, City: "Default", Fee: 20_000, IsDefault: true}
	return store
}

func (m *memoryShippingRates) List(context.Context) ([]entity.ShippingRate, error) {
	out := make([]entity.ShippingRate, 0, len(m.rates))
	for _, rate := range m.rates {
		out = append(out, *rate)
	}
	return out, nil
}

func (m *memoryShippingRates) GetByID(_ context.Context, id uuid.UUID) (*entity.ShippingRate, error) {
	rate, ok := m.rates[id]
	if !ok {
		return nil, apperrors.NotFound("shipping rate not found")
	}
	clone := *rate
	return &clone, nil
}

func (m *memoryShippingRates) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.ShippingRate, error) {
	return m.GetByID(ctx, id)
}

func (m *memoryShippingRates) FindByCity(_ context.Context, city string) (*entity.ShippingRate, error) {
	key := entity.CityKey(city)
	for _, rate := range m.rates {
		if entity.CityKey(rate.City) == key {
			clone := *rate
			return &clone, nil
		}
	}
	return nil, nil
}

func (m *memoryShippingRates) GetDefault(_ context.Context) (*entity.ShippingRate, error) {
	for _, rate := range m.rates {
		if rate.IsDefault {
			clone := *rate
			return &clone, nil
		}
	}
	return nil, apperrors.NotFound("shipping rate not found")
}

func (m *memoryShippingRates) Create(_ context.Context, rate *entity.ShippingRate) error {
	if rate.ID == uuid.Nil {
		rate.ID = uuid.New()
	}
	for _, existing := range m.rates {
		if entity.CityKey(existing.City) == entity.CityKey(rate.City) {
			return apperrors.Conflict("shipping rate city or default already exists")
		}
		if rate.IsDefault && existing.IsDefault {
			return apperrors.Conflict("shipping rate city or default already exists")
		}
	}
	clone := *rate
	m.rates[rate.ID] = &clone
	return nil
}

func (m *memoryShippingRates) Update(_ context.Context, rate *entity.ShippingRate) error {
	if _, ok := m.rates[rate.ID]; !ok {
		return apperrors.NotFound("shipping rate not found")
	}
	for _, existing := range m.rates {
		if existing.ID != rate.ID && entity.CityKey(existing.City) == entity.CityKey(rate.City) {
			return apperrors.Conflict("shipping rate city or default already exists")
		}
	}
	clone := *rate
	m.rates[rate.ID] = &clone
	return nil
}

func (m *memoryShippingRates) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.rates[id]; !ok {
		return apperrors.NotFound("shipping rate not found")
	}
	delete(m.rates, id)
	return nil
}

func (m *memoryShippingRates) ClearDefault(_ context.Context) error {
	for _, rate := range m.rates {
		rate.IsDefault = false
	}
	return nil
}

func (m *memoryShippingRates) ResolveFee(ctx context.Context, city string) (int64, error) {
	matched, err := m.FindByCity(ctx, city)
	if err != nil {
		return 0, err
	}
	if matched != nil {
		return matched.Fee, nil
	}
	fallback, err := m.GetDefault(ctx)
	if err != nil {
		return 0, err
	}
	return fallback.Fee, nil
}

var _ repository.ShippingRateRepository = (*memoryShippingRates)(nil)

func TestResolveFeeUsesCityThenDefault(t *testing.T) {
	t.Parallel()
	rates := newMemoryShippingRates()
	if err := rates.Create(context.Background(), &entity.ShippingRate{City: "Jakarta", Fee: 15_000}); err != nil {
		t.Fatalf("seed city: %v", err)
	}

	cityFee, err := rates.ResolveFee(context.Background(), "  jakarta ")
	if err != nil || cityFee != 15_000 {
		t.Fatalf("city fee=%d err=%v", cityFee, err)
	}
	defaultFee, err := rates.ResolveFee(context.Background(), "Bandung")
	if err != nil || defaultFee != 20_000 {
		t.Fatalf("default fee=%d err=%v", defaultFee, err)
	}
}

func TestShippingRateAdminGuards(t *testing.T) {
	t.Parallel()
	rates := newMemoryShippingRates()
	svc := NewShippingRateService(rates, passthroughTX{})

	created, err := svc.Create(context.Background(), dto.UpsertShippingRateRequest{City: " Jakarta ", Fee: feePtr(15_000)})
	if err != nil || created.City != "Jakarta" || created.IsDefault {
		t.Fatalf("create city: %#v err=%v", created, err)
	}

	_, err = svc.Create(context.Background(), dto.UpsertShippingRateRequest{City: "jakarta", Fee: feePtr(10_000)})
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected duplicate city conflict, got %v", err)
	}

	var defaultID uuid.UUID
	for _, rate := range rates.rates {
		if rate.IsDefault {
			defaultID = rate.ID
		}
	}
	if err := svc.Delete(context.Background(), defaultID); err == nil {
		t.Fatal("expected default delete to fail")
	} else if appErr, ok := apperrors.AsAppError(err); !ok || appErr.Kind != apperrors.KindConflict {
		t.Fatalf("expected conflict deleting default, got %v", err)
	}

	unset := false
	_, err = svc.Update(context.Background(), defaultID, dto.UpsertShippingRateRequest{
		City: "Default", Fee: feePtr(20_000), IsDefault: &unset,
	})
	if err == nil || !strings.Contains(err.Error(), "default") {
		t.Fatalf("expected unset default conflict, got %v", err)
	}

	makeDefault := true
	updated, err := svc.Update(context.Background(), created.ID, dto.UpsertShippingRateRequest{
		City: "Jakarta", Fee: feePtr(18_000), IsDefault: &makeDefault,
	})
	if err != nil || !updated.IsDefault || updated.Fee != 18_000 {
		t.Fatalf("transfer default: %#v err=%v", updated, err)
	}
	if err := svc.Delete(context.Background(), defaultID); err != nil {
		t.Fatalf("old default should now be deletable: %v", err)
	}
}

func TestShippingRateRejectsInvalidFeeAndCity(t *testing.T) {
	t.Parallel()
	svc := NewShippingRateService(newMemoryShippingRates(), passthroughTX{})
	_, err := svc.Create(context.Background(), dto.UpsertShippingRateRequest{City: "J", Fee: feePtr(1000)})
	if err == nil {
		t.Fatal("expected city validation")
	}
	_, err = svc.Create(context.Background(), dto.UpsertShippingRateRequest{City: "Medan", Fee: feePtr(-1)})
	if err == nil {
		t.Fatal("expected fee validation")
	}
	_, err = svc.Create(context.Background(), dto.UpsertShippingRateRequest{City: "Medan"})
	if err == nil {
		t.Fatal("expected missing fee validation")
	}
	appErr, ok := apperrors.AsAppError(err)
	if !ok || appErr.Kind != apperrors.KindValidation {
		t.Fatalf("expected missing fee validation, got %#v", err)
	}
	created, err := svc.Create(context.Background(), dto.UpsertShippingRateRequest{City: "Medan", Fee: feePtr(0)})
	if err != nil || created.Fee != 0 {
		t.Fatalf("explicit zero fee should be allowed: %#v err=%v", created, err)
	}
}

func feePtr(value int64) *int64 {
	return &value
}
