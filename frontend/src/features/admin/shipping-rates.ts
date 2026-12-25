import type { ShippingRate } from "./types";

export function sortShippingRates(rates: ShippingRate[]): ShippingRate[] {
  return [...rates].sort((left, right) => {
    if (left.is_default !== right.is_default) {
      return left.is_default ? -1 : 1;
    }
    return left.city.localeCompare(right.city, "id");
  });
}

export function canDeleteShippingRate(rate: Pick<ShippingRate, "is_default">): boolean {
  return !rate.is_default;
}
