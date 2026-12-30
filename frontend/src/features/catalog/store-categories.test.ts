import { describe, expect, it } from "vitest";

import { isTestCategory, storeCategories } from "./store-categories";
import type { Category } from "./types";

function category(id: string, name: string, slug: string): Category {
  return { id, name, slug, description: "" };
}

describe("store categories", () => {
  it.each([
    ["race-cat-2a851d5b", "Race Cat 2a851d5b"],
    ["coupon-race-82dcc5b5", "Coupon Race 82dcc5b5"],
    ["preview-cat-0a1b2c3d", "Preview Cat 0a1b2c3d"],
    ["test", "test"],
    ["test-2", "Test 2"],
    ["testing", "Testing"],
    ["test-category", "Test Category"],
    ["kategori-tes", "Kategori Tes"],
    ["dummy1", "Dummy1"],
  ])("hides test leftover %s", (slug, name) => {
    expect(isTestCategory(slug, name)).toBe(true);
  });

  it("hides a leftover when only the name or the slug matches", () => {
    expect(isTestCategory("custom-slug", "  TEST ")).toBe(true);
    expect(isTestCategory("race-cat-2a851d5b", "Renamed")).toBe(true);
  });

  it.each([
    ["running", "Running"],
    ["sneakers", "Sneakers"],
    ["casual", "Casual"],
    ["basketball", "Basketball"],
    ["training", "Training"],
    ["trail-running", "Trail Running"],
    ["contest", "Contest"],
    ["tested-gear", "Tested Gear"],
    ["race-day", "Race Day"],
    ["race-cat", "Race Cat"],
    ["kids-2", "Kids 2"],
  ])("keeps store category %s", (slug, name) => {
    expect(isTestCategory(slug, name)).toBe(false);
  });

  it("keeps order and drops leftovers, duplicates, and incomplete rows", () => {
    const running = category("1", "Running", "running");
    const hiking = category("2", "Hiking", "hiking");
    expect(
      storeCategories([
        running,
        category("3", "Race Cat 2a851d5b", "race-cat-2a851d5b"),
        running,
        category("4", "Blank", " "),
        hiking,
      ]),
    ).toEqual([running, hiking]);
  });

  it("returns an empty list for a missing payload", () => {
    expect(storeCategories(null)).toEqual([]);
    expect(storeCategories(undefined)).toEqual([]);
  });
});
