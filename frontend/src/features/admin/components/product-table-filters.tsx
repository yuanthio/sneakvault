"use client";

import { useEffect, useState } from "react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

import { adminCategoryLabel, selectedCategoryLabel } from "../category-label";
import {
  ADMIN_PRODUCT_STATUS_OPTIONS,
  adminProductSearchError,
  hasAdminProductFilters,
  parseAdminProductStatus,
  type AdminProductFilters,
} from "../product-filters";
import type { AdminCategory } from "../types";

// Category values are UUIDs, so this sentinel cannot collide with one.
const ALL_CATEGORIES = "all";

type ProductTableFiltersProps = {
  filters: AdminProductFilters;
  categories: AdminCategory[] | undefined;
  onChange: (patch: Partial<Omit<AdminProductFilters, "page">>) => void;
  onClear: () => void;
};

export function ProductTableFilters({ filters, categories, onChange, onClear }: ProductTableFiltersProps) {
  const [search, setSearch] = useState(filters.q);
  const searchError = adminProductSearchError(search);

  useEffect(() => {
    setSearch(filters.q);
  }, [filters.q]);

  // Applying a dropdown also applies typed search text, so the input and the
  // table never disagree. Search runs on submit to respect the admin rate limit.
  const apply = (patch: Partial<Omit<AdminProductFilters, "page">>) => {
    onChange(searchError ? patch : { q: search, ...patch });
  };

  return (
    <form
      role="search"
      aria-label="Filter products"
      className="grid gap-4 border border-border bg-white p-4 md:grid-cols-[minmax(0,1fr)_220px_160px_auto]"
      onSubmit={(event) => {
        event.preventDefault();
        if (!searchError) {
          apply({});
        }
      }}
    >
      <div className="space-y-2">
        <Label htmlFor="admin-product-search">Search</Label>
        <Input
          id="admin-product-search"
          type="search"
          value={search}
          placeholder="Name or brand"
          aria-invalid={searchError ? true : undefined}
          aria-describedby={searchError ? "admin-product-search-error" : undefined}
          onChange={(event) => {
            setSearch(event.target.value);
            // Emptying the box (including its clear button) drops the search right away.
            if (event.target.value === "" && filters.q) {
              onChange({ q: "" });
            }
          }}
        />
        {searchError ? (
          <p id="admin-product-search-error" className="text-sm text-destructive">
            {searchError}
          </p>
        ) : null}
      </div>

      <div className="space-y-2">
        <Label htmlFor="admin-product-category">Category</Label>
        <Select
          value={filters.category || ALL_CATEGORIES}
          onValueChange={(next) =>
            apply({ category: typeof next === "string" && next !== ALL_CATEGORIES ? next : "" })
          }
        >
          <SelectTrigger id="admin-product-category" className="w-full">
            <SelectValue>
              {(selected) =>
                typeof selected !== "string" || selected === ALL_CATEGORIES
                  ? "All categories"
                  : (selectedCategoryLabel(selected, categories) ??
                    (categories ? "Unknown category" : "Selected category"))
              }
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL_CATEGORIES}>All categories</SelectItem>
            {categories?.map((category) => (
              <SelectItem key={category.id} value={category.id}>
                {adminCategoryLabel(category)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="space-y-2">
        <Label htmlFor="admin-product-status">Status</Label>
        <Select
          value={filters.status}
          onValueChange={(next) => apply({ status: parseAdminProductStatus(next) })}
        >
          <SelectTrigger id="admin-product-status" className="w-full">
            <SelectValue>
              {(selected) => ADMIN_PRODUCT_STATUS_OPTIONS.find((option) => option.value === selected)?.label}
            </SelectValue>
          </SelectTrigger>
          <SelectContent>
            {ADMIN_PRODUCT_STATUS_OPTIONS.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="flex gap-2 md:pt-[1.375rem]">
        <Button type="submit">Search</Button>
        {hasAdminProductFilters(filters) ? (
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setSearch("");
              onClear();
            }}
          >
            Clear
          </Button>
        ) : null}
      </div>
    </form>
  );
}
