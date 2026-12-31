import { describe, expect, it } from "vitest";

import { catalogHeading, findCategoryByFilter, findCategoryBySlug, storeCategories } from "./store-categories";
import type { Category } from "./types";

function category(id: string, name: string, slug: string): Category {
  return { id, name, slug, description: "" };
}

const running = category("1", "Running", "running");

describe("store categories", () => {
  it.each([
    ["race-cat-2a851d5b", "Race Cat 2a851d5b"],
    ["test", "test"],
    ["kategori-tes", "Kategori Tes"],
    ["dummy1", "Dummy1"],
  ])("keeps %s when the backend returns it", (slug, name) => {
    const shown = category("2", name, slug);
    expect(storeCategories([shown])).toEqual([shown]);
  });

  it("keeps order and drops duplicates and incomplete rows", () => {
    const hiking = category("2", "Hiking", "hiking");
    const malformed = { id: "5", name: 7, slug: "x" } as unknown as Category;
    expect(
      storeCategories([running, running, category("4", "Blank", " "), malformed, null as unknown as Category, hiking]),
    ).toEqual([running, hiking]);
  });

  it("returns an empty list for a missing payload", () => {
    expect(storeCategories(null)).toEqual([]);
    expect(storeCategories(undefined)).toEqual([]);
    expect(storeCategories({} as Category[])).toEqual([]);
  });
});

describe("category lookup", () => {
  it("matches a page slug exactly", () => {
    expect(findCategoryBySlug([running], "running")).toBe(running);
    expect(findCategoryBySlug([running], "test")).toBeNull();
    expect(findCategoryBySlug([running], "1")).toBeNull();
    expect(findCategoryBySlug(null, "running")).toBeNull();
  });

  it("resolves filters by slug or ID", () => {
    expect(findCategoryByFilter([running], "Running")).toBe(running);
    expect(findCategoryByFilter([running], "1")).toBe(running);
    expect(findCategoryByFilter([running], "")).toBeNull();
  });

  it("does not echo an unknown or hidden category in the heading", () => {
    expect(catalogHeading([running], "")).toBe("All footwear");
    expect(catalogHeading([running], "running")).toBe("Running");
    expect(catalogHeading([running], "secret-drop")).toBe("Category unavailable");
  });
});
