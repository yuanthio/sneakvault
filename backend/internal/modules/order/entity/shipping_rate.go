package entity

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	MaxShippingCityLength = 100
	MaxShippingFee        = 50_000_000
)

// ShippingRate is a store shipping fee for one city, or the fallback default.
type ShippingRate struct {
	ID        uuid.UUID
	City      string
	Fee       int64
	IsDefault bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// DisplayCity trims and collapses internal whitespace for stored city names.
func DisplayCity(city string) string {
	return strings.Join(strings.Fields(city), " ")
}

// CityKey is the case-insensitive lookup key for a shipping city.
func CityKey(city string) string {
	return strings.ToLower(DisplayCity(city))
}

// ValidateShippingCity checks a normalized city name.
func ValidateShippingCity(city string) bool {
	display := DisplayCity(city)
	length := utf8.RuneCountInString(display)
	return length >= 2 && length <= MaxShippingCityLength
}

// ValidateShippingFee accepts a non-negative store shipping fee in IDR.
func ValidateShippingFee(fee int64) bool {
	return fee >= 0 && fee <= MaxShippingFee
}
