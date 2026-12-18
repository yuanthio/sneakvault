package entity

import "testing"

func TestProductVariantEffectivePrice(t *testing.T) {
	t.Parallel()

	override := int64(1_599_000)
	cases := []struct {
		name      string
		variant   ProductVariant
		basePrice int64
		want      int64
	}{
		{
			name:      "uses base when override nil",
			variant:   ProductVariant{Size: "42"},
			basePrice: 1_499_000,
			want:      1_499_000,
		},
		{
			name:      "uses override when set",
			variant:   ProductVariant{Size: "43", PriceOverride: &override},
			basePrice: 1_499_000,
			want:      override,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tc.variant.EffectivePrice(tc.basePrice)
			if got != tc.want {
				t.Fatalf("EffectivePrice() = %d, want %d", got, tc.want)
			}
		})
	}
}
