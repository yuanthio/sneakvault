import { describe, expect, it } from "vitest";

import { DEFAULT_CATALOG_FILTERS } from "./filters";
import {
  CATALOG_PAGE_PATH,
  catalogPagePath,
  catalogSearchPath,
  descriptionSnippet,
  landingCatalogRedirectPath,
  sanitizeCatalogSearch,
} from "./routes";

describe("catalogPagePath", () => {
  it("returns /catalog for default filters and keeps active query values", () => {
    expect(catalogPagePath()).toBe(CATALOG_PAGE_PATH);
    expect(
      catalogPagePath({
        ...DEFAULT_CATALOG_FILTERS,
        q: "Vault",
        inStock: true,
      }),
    ).toBe("/catalog?q=Vault&in_stock=true");
  });
});

describe("catalogSearchPath", () => {
  it("sends header search to the catalog and drops blank queries", () => {
    expect(catalogSearchPath("  Apex  ")).toBe("/catalog?q=Apex");
    expect(catalogSearchPath("   ")).toBe("/catalog");
  });

  it("caps oversized search text before it enters the URL", () => {
    const oversized = ` ${"a".repeat(120)} `;
    expect(sanitizeCatalogSearch(oversized)).toHaveLength(100);
    expect(catalogSearchPath(oversized)).toBe(`/catalog?q=${"a".repeat(100)}`);
  });

  it("keeps search destinations on the catalog path", () => {
    expect(catalogSearchPath("https://evil.example")).toBe(
      "/catalog?q=https%3A%2F%2Fevil.example",
    );
    expect(catalogSearchPath("//evil.example")).toBe("/catalog?q=%2F%2Fevil.example");
  });
});

describe("landingCatalogRedirectPath", () => {
  it("keeps the landing page when no catalog query is present", () => {
    expect(landingCatalogRedirectPath({})).toBeNull();
    expect(landingCatalogRedirectPath({ utm_source: "newsletter" })).toBeNull();
  });

  it("moves old catalog bookmarks from / to /catalog", () => {
    expect(landingCatalogRedirectPath({ q: " runner " })).toBe("/catalog?q=runner");
    expect(landingCatalogRedirectPath({ category: "running", page: "2" })).toBe(
      "/catalog?category=running&page=2",
    );
    expect(landingCatalogRedirectPath({ brand: " Apex Lab " })).toBe("/catalog?brand=Apex+Lab");
  });
});

describe("descriptionSnippet", () => {
  it("collapses whitespace and shortens long descriptions", () => {
    expect(descriptionSnippet("  Soft   court pair.  ")).toBe("Soft court pair.");
    expect(descriptionSnippet("abcdefghij", 6)).toBe("abcdef…");
    expect(descriptionSnippet("😀😀😀😀", 2)).toBe("😀😀…");
    expect(descriptionSnippet("   ")).toBe("");
  });
});
