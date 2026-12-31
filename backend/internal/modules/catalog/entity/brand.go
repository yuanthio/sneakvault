package entity

// MaxBrandRunes bounds both stored brands and the brand filter, so every
// listed brand can be used as a filter value.
const (
	MaxBrandRunes = 100
	// MaxListedBrands keeps the public option list and its cache entry bounded.
	MaxListedBrands = 200
)

// Brand is one filter option derived from active storefront products.
type Brand struct {
	Name         string
	ProductCount int64
}
