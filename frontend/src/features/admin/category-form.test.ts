import { describe, expect, it } from "vitest";

import {
  EMPTY_CATEGORY_FORM,
  categoryDeleteErrorMessage,
  categoryFieldError,
  categoryFormValues,
  categoryPayload,
  categorySavedMessage,
  isCategoryHidden,
} from "./category-form";
import { categorySchema, categorySlugify } from "./schemas";
import type { AdminCategory } from "./types";

const visible: AdminCategory = { id: "1", name: "Trail", slug: "trail", description: "Off road", is_storefront: true };
const hidden: AdminCategory = { ...visible, is_storefront: false };

const valid = { ...EMPTY_CATEGORY_FORM, name: "Trail" };

function errorPaths(input: unknown): string[] {
  const result = categorySchema.safeParse(input);
  return result.success ? [] : result.error.issues.map((issue) => String(issue.path[0]));
}

describe("category form schema", () => {
  it("defaults new categories to the storefront", () => {
    expect(EMPTY_CATEGORY_FORM.is_storefront).toBe(true);
    expect(categorySchema.parse({ ...valid, name: "  Trail  " }).name).toBe("Trail");
  });

  it("requires a real boolean for the storefront switch", () => {
    for (const value of [undefined, null, "false", 0]) {
      expect(errorPaths({ ...valid, is_storefront: value })).toEqual(["is_storefront"]);
    }
  });

  it("reports each invalid field", () => {
    expect(errorPaths({ ...valid, name: " a " })).toEqual(["name"]);
    expect(errorPaths({ ...valid, slug: "a".repeat(81) })).toEqual(["slug"]);
    expect(errorPaths({ ...valid, description: "a".repeat(256) })).toEqual(["description"]);
    expect(errorPaths({ ...valid, description: "bad\u0000text" })).toEqual(["description"]);
  });

  it("rejects values the backend cannot turn into a slug", () => {
    expect(errorPaths({ ...valid, slug: "!!!" })).toEqual(["slug"]);
    expect(errorPaths({ ...valid, name: "靴靴" })).toEqual(["slug"]);
    expect(errorPaths({ ...valid, name: "靴靴", slug: "shoes" })).toEqual([]);
    expect(categorySlugify("  Trail & Road ")).toBe("trail-road");
  });
});

describe("category form mapping", () => {
  it("loads the stored visibility into the form", () => {
    expect(categoryFormValues(hidden).is_storefront).toBe(false);
    expect(categoryFormValues(visible)).toEqual({
      name: "Trail",
      slug: "trail",
      description: "Off road",
      is_storefront: true,
    });
  });

  it("treats a missing flag as hidden", () => {
    expect(isCategoryHidden({})).toBe(true);
    expect(isCategoryHidden({ is_storefront: "true" })).toBe(true);
    expect(isCategoryHidden(visible)).toBe(false);
  });

  it("always sends the flag on create", () => {
    expect(categoryPayload(valid).is_storefront).toBe(true);
    expect(categoryPayload({ ...valid, is_storefront: false }).is_storefront).toBe(false);
  });

  it("sends the flag on update only when it changed", () => {
    expect(categoryPayload({ ...categoryFormValues(hidden), name: "Renamed" }, hidden)).not.toHaveProperty(
      "is_storefront",
    );
    expect(categoryPayload({ ...categoryFormValues(hidden), is_storefront: true }, hidden).is_storefront).toBe(true);
    expect(categoryPayload({ ...categoryFormValues(visible), is_storefront: false }, visible).is_storefront).toBe(
      false,
    );
  });

  it("describes the saved result", () => {
    expect(categorySavedMessage(visible)).toBe("Category created");
    expect(categorySavedMessage(hidden)).toContain("hidden");
    expect(categorySavedMessage(visible, visible)).toBe("Category updated");
    expect(categorySavedMessage(hidden, visible)).toBe("Category hidden from the storefront");
    expect(categorySavedMessage(visible, hidden)).toBe("Category is now visible on the storefront");
  });

  it("maps conflicts by error code", () => {
    expect(categoryFieldError("conflict")?.field).toBe("slug");
    expect(categoryFieldError("validation")).toBeNull();
    expect(categoryDeleteErrorMessage("conflict")).toContain("still has products");
    expect(categoryDeleteErrorMessage(undefined)).toBeNull();
  });
});
