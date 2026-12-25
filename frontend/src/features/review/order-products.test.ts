import { describe, expect, it } from "vitest";

import { findMemberReviewForProduct, resolveDisplayedReview, uniqueOrderProducts } from "./order-products";

describe("uniqueOrderProducts", () => {
  it("keeps one entry per product when an order has two sizes", () => {
    expect(
      uniqueOrderProducts([
        { product_id: "p1", product_slug: "air-max", product_name: "Air Max" },
        { product_id: "p1", product_slug: "air-max", product_name: "Air Max" },
        { product_id: "p2", product_slug: "dunk", product_name: "Dunk" },
      ]),
    ).toEqual([
      { product_id: "p1", product_slug: "air-max", product_name: "Air Max" },
      { product_id: "p2", product_slug: "dunk", product_name: "Dunk" },
    ]);
  });

  it("skips items without a product id", () => {
    expect(uniqueOrderProducts([{ product_id: "  ", product_slug: "", product_name: "Unknown" }])).toEqual([]);
  });
});

describe("findMemberReviewForProduct", () => {
  it("returns the member review for that product", () => {
    const reviews = [
      { product_id: "p1", id: "r1" },
      { product_id: "p2", id: "r2" },
    ];
    expect(findMemberReviewForProduct(reviews, "p2")?.id).toBe("r2");
    expect(findMemberReviewForProduct(reviews, "p3")).toBeUndefined();
  });
});

describe("resolveDisplayedReview", () => {
  it("keeps a just-saved review visible before the member list refetch arrives", () => {
    expect(resolveDisplayedReview(undefined, { id: "r1" }, null)?.id).toBe("r1");
  });

  it("prefers the cached review once it arrives", () => {
    expect(resolveDisplayedReview({ id: "r1" }, { id: "r1" }, null)?.id).toBe("r1");
  });

  it("hides a deleted review while the member list still contains it", () => {
    expect(resolveDisplayedReview({ id: "r1" }, { id: "r1" }, "r1")).toBeUndefined();
  });
});
