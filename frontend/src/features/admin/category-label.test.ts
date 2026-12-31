import { describe, expect, it } from "vitest";

import { hiddenCategoryIDs, selectedCategoryLabel } from "./category-label";

const categories = [
  { id: "11111111-1111-1111-1111-111111111101", name: "Running", is_storefront: true },
  { id: "11111111-1111-1111-1111-111111111102", name: "Basketball", is_storefront: true },
  { id: "11111111-1111-1111-1111-111111111103", name: "Archive", is_storefront: false },
];

describe("selectedCategoryLabel", () => {
  it("returns the category name for a selected id", () => {
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111102", categories)).toBe("Basketball");
  });

  it("marks hidden categories", () => {
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111103", categories)).toBe("Archive (hidden)");
  });

  it("returns null when nothing is selected or the id is unknown", () => {
    expect(selectedCategoryLabel("", categories)).toBeNull();
    expect(selectedCategoryLabel("   ", categories)).toBeNull();
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111199", categories)).toBeNull();
    expect(selectedCategoryLabel("11111111-1111-1111-1111-111111111101", undefined)).toBeNull();
  });
});

describe("hiddenCategoryIDs", () => {
  it("collects only hidden categories", () => {
    expect([...hiddenCategoryIDs(categories)]).toEqual(["11111111-1111-1111-1111-111111111103"]);
    expect(hiddenCategoryIDs(undefined).size).toBe(0);
  });
});
