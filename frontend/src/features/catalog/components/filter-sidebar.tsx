"use client";

import { MagnifyingGlass, SlidersHorizontal, X } from "@phosphor-icons/react";
import { useEffect, useState } from "react";

import { SlideOver } from "@/components/motion/slide-over";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { formatShoeSize } from "@/lib/format";

import { resolveBrandFilter } from "../brands";
import {
  CATALOG_SEARCH_MAX_LENGTH,
  DEFAULT_CATALOG_FILTERS,
  SHOE_SIZES,
  SORT_OPTIONS,
  sanitizeCatalogSearch,
} from "../filters";
import type { BrandOption, CatalogFilters, Category, ProductSort } from "../types";

type FilterSidebarProps = {
  categories: Category[];
  brands: BrandOption[];
  value: CatalogFilters;
  onChange: (next: CatalogFilters) => void;
  lockedCategory?: string;
};

export function FilterSidebar({
  categories,
  brands,
  value,
  onChange,
  lockedCategory,
}: FilterSidebarProps) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const [draft, setDraft] = useState(value);

  useEffect(() => {
    setDraft(value);
  }, [value]);

  const apply = (next: CatalogFilters) => {
    const normalized = {
      ...next,
      q: sanitizeCatalogSearch(next.q),
      brand: resolveBrandFilter(next.brand, brands),
      page: 1,
      category: lockedCategory || next.category,
    };
    setDraft(normalized);
    onChange(normalized);
  };

  const reset = () => {
    const cleared = {
      ...DEFAULT_CATALOG_FILTERS,
      category: lockedCategory || "",
    };
    setDraft(cleared);
    onChange(cleared);
  };

  const form = (
    <div className="space-y-7">
      <div className="space-y-2">
        <Label htmlFor="catalog-search">Search</Label>
        <div className="relative">
          <MagnifyingGlass
            size={16}
            weight="bold"
            className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="catalog-search"
            value={draft.q}
            placeholder="Name, brand, SKU, or description"
            className="pl-8"
            maxLength={CATALOG_SEARCH_MAX_LENGTH}
            onChange={(event) => setDraft((prev) => ({ ...prev, q: event.target.value }))}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                event.preventDefault();
                apply(draft);
              }
            }}
          />
        </div>
      </div>

      {!lockedCategory ? (
        <fieldset className="space-y-3">
          <legend className="text-sm font-medium text-foreground">Category</legend>
          <div className="flex flex-wrap gap-2">
            <FilterChip
              active={!draft.category}
              label="All"
              onClick={() => apply({ ...draft, category: "" })}
            />
            {categories.map((category) => (
              <FilterChip
                key={category.id}
                active={draft.category === category.slug}
                label={category.name}
                onClick={() => apply({ ...draft, category: category.slug })}
              />
            ))}
          </div>
        </fieldset>
      ) : null}

      <div className="space-y-2">
        <Label htmlFor="catalog-brand">Brand</Label>
        <select
          id="catalog-brand"
          className="h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
          value={resolveBrandFilter(draft.brand, brands)}
          onChange={(event) => apply({ ...draft, brand: event.target.value })}
        >
          <option value="">All brands</option>
          {brands.map((brand) => (
            <option key={brand.name} value={brand.name}>
              {brand.name} ({brand.product_count})
            </option>
          ))}
          {draft.brand &&
          resolveBrandFilter(draft.brand, brands) === draft.brand &&
          !brands.some((brand) => brand.name === draft.brand) ? (
            <option value={draft.brand}>{draft.brand}</option>
          ) : null}
        </select>
      </div>

      <fieldset className="space-y-3">
        <legend className="text-sm font-medium text-foreground">Size (EU)</legend>
        <div className="grid grid-cols-4 gap-2">
          {SHOE_SIZES.map((size) => (
            <button
              key={size}
              type="button"
              onClick={() =>
                apply({
                  ...draft,
                  size: draft.size === size ? "" : size,
                })
              }
              className={[
                "h-9 rounded-md border text-sm transition-colors duration-150",
                draft.size === size
                  ? "border-foreground bg-foreground text-primary-foreground"
                  : "border-border bg-white text-foreground hover:bg-muted",
              ].join(" ")}
              aria-pressed={draft.size === size}
            >
              {formatShoeSize(size).replace("EU ", "")}
            </button>
          ))}
        </div>
      </fieldset>

      <div className="grid grid-cols-2 gap-3">
        <div className="space-y-2">
          <Label htmlFor="min-price">Min price</Label>
          <Input
            id="min-price"
            inputMode="numeric"
            placeholder="0"
            value={draft.minPrice}
            onChange={(event) =>
              setDraft((prev) => ({ ...prev, minPrice: event.target.value.replace(/[^\d]/g, "") }))
            }
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="max-price">Max price</Label>
          <Input
            id="max-price"
            inputMode="numeric"
            placeholder="Any"
            value={draft.maxPrice}
            onChange={(event) =>
              setDraft((prev) => ({ ...prev, maxPrice: event.target.value.replace(/[^\d]/g, "") }))
            }
          />
        </div>
      </div>

      <label className="flex items-center gap-2 text-sm text-foreground">
        <input
          type="checkbox"
          className="size-4 rounded-sm border-border accent-[var(--sv-ink)]"
          checked={draft.inStock}
          onChange={(event) => apply({ ...draft, inStock: event.target.checked })}
        />
        In stock only
      </label>

      <div className="space-y-2">
        <Label htmlFor="catalog-sort">Sort</Label>
        <select
          id="catalog-sort"
          className="h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50"
          value={draft.sort}
          onChange={(event) =>
            apply({ ...draft, sort: event.target.value as ProductSort })
          }
        >
          {SORT_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </div>

      <div className="flex flex-wrap gap-2">
        <Button type="button" onClick={() => apply(draft)}>
          Apply filters
        </Button>
        <Button type="button" variant="outline" onClick={reset}>
          Reset
        </Button>
      </div>
    </div>
  );

  return (
    <>
      <div className="lg:hidden">
        <Button type="button" variant="outline" onClick={() => setMobileOpen(true)}>
          <SlidersHorizontal size={16} weight="bold" />
          Filters
        </Button>
        <SlideOver open={mobileOpen} onClose={() => setMobileOpen(false)} title="Catalog filters">
          <div className="flex items-center justify-between border-b border-border/70 px-5 py-4">
            <h2 className="font-[family-name:var(--font-display)] text-lg font-bold">Filters</h2>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label="Close filters"
              onClick={() => setMobileOpen(false)}
            >
              <X size={16} weight="bold" />
            </Button>
          </div>
          <div className="overflow-y-auto px-5 py-5">{form}</div>
        </SlideOver>
      </div>

      <aside className="hidden lg:block">
        <div className="sticky top-6 space-y-4">
          <h2 className="font-[family-name:var(--font-display)] text-xl font-bold tracking-tight">
            Filters
          </h2>
          {form}
        </div>
      </aside>
    </>
  );
}

function FilterChip({
  active,
  label,
  onClick,
}: {
  active: boolean;
  label: string;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={active}
      className={[
        "rounded-md border px-3 py-1.5 text-xs font-medium transition-colors duration-150",
        active
          ? "border-foreground bg-foreground text-primary-foreground"
          : "border-border bg-white text-foreground hover:bg-muted",
      ].join(" ")}
    >
      {label}
    </button>
  );
}
