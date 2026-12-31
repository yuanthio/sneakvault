import { afterEach, describe, expect, it, vi } from "vitest";

import { DEFAULT_CATALOG_FILTERS } from "./filters";
import { fetchBrands, fetchCategories, fetchProductBySlug, fetchProducts } from "./server";

function mockFetch(status: number, body: unknown) {
  const fetchMock = vi.fn(async () => new Response(JSON.stringify(body), { status }));
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("catalog server fetching", () => {
  it("bypasses the Next.js data cache so visibility changes apply immediately", async () => {
    const fetchMock = mockFetch(200, { success: true, data: [] });
    await fetchCategories();
    await fetchBrands();
    await fetchProducts(DEFAULT_CATALOG_FILTERS);
    await fetchProductBySlug("runner");
    expect(fetchMock).toHaveBeenCalledTimes(4);
    for (const call of fetchMock.mock.calls as unknown as [string, RequestInit][]) {
      expect(call[1].cache).toBe("no-store");
      expect(call[1]).not.toHaveProperty("next");
    }
  });

  it("sends the brand filter and ignores a failed brand list", async () => {
    const fetchMock = mockFetch(200, { success: true, data: [], meta: { page: 1, page_size: 20, total_items: 0, total_pages: 0 } });
    await fetchProducts({ ...DEFAULT_CATALOG_FILTERS, brand: "Apex Lab" });
    const requested = fetchMock.mock.calls[0] as unknown as [string] | undefined;
    expect(requested?.[0]).toContain("brand=Apex+Lab");

    mockFetch(500, { success: false });
    expect(await fetchBrands()).toEqual([]);
  });

  it("keeps backend totals and pagination", async () => {
    const meta = { page: 2, page_size: 20, total_items: 41, total_pages: 3 };
    mockFetch(200, { success: true, data: [{ id: "1" }], meta });
    expect(await fetchProducts({ ...DEFAULT_CATALOG_FILTERS, page: 2 })).toEqual({ items: [{ id: "1" }], meta });
  });

  it("returns null for hidden or invalid products and throws on other failures", async () => {
    mockFetch(404, { success: false });
    expect(await fetchProductBySlug("hidden")).toBeNull();
    mockFetch(400, { success: false });
    expect(await fetchProductBySlug(" ")).toBeNull();
    mockFetch(500, { success: false });
    await expect(fetchProductBySlug("broken")).rejects.toThrow("500");
  });

  it("never resolves dot segments into another API path", async () => {
    const fetchMock = mockFetch(200, { success: true, data: {} });
    expect(await fetchProductBySlug("..")).toBeNull();
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
