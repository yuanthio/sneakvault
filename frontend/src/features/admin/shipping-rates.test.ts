import { describe, expect, it } from "vitest";

import { canDeleteShippingRate, sortShippingRates } from "./shipping-rates";
import type { ShippingRate } from "./types";

const rates: ShippingRate[] = [
  {
    id: "1",
    city: "Jakarta",
    fee: 15_000,
    is_default: false,
    created_at: "2026-12-25T00:00:00Z",
    updated_at: "2026-12-25T00:00:00Z",
  },
  {
    id: "2",
    city: "Default",
    fee: 20_000,
    is_default: true,
    created_at: "2026-12-25T00:00:00Z",
    updated_at: "2026-12-25T00:00:00Z",
  },
  {
    id: "3",
    city: "Bandung",
    fee: 18_000,
    is_default: false,
    created_at: "2026-12-25T00:00:00Z",
    updated_at: "2026-12-25T00:00:00Z",
  },
];

describe("sortShippingRates", () => {
  it("lists the default rate first, then cities alphabetically", () => {
    expect(sortShippingRates(rates).map((rate) => rate.city)).toEqual([
      "Default",
      "Bandung",
      "Jakarta",
    ]);
  });
});

describe("canDeleteShippingRate", () => {
  it("blocks deleting the default rate", () => {
    expect(canDeleteShippingRate({ is_default: true })).toBe(false);
    expect(canDeleteShippingRate({ is_default: false })).toBe(true);
  });
});
