"use client";

import { Controller, type UseFormReturn } from "react-hook-form";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";

import { hiddenCategoryIDs } from "../category-label";
import type { ProductValues } from "../schemas";
import type { AdminCategory } from "../types";
import { CategorySelect } from "./category-select";

type ProductFormFieldsProps = {
  form: UseFormReturn<ProductValues>;
  categories: AdminCategory[] | undefined;
  idPrefix: string;
  showActiveToggle?: boolean;
};

export function ProductFormFields({
  form,
  categories,
  idPrefix,
  showActiveToggle = false,
}: ProductFormFieldsProps) {
  return (
    <>
      <div className="space-y-2">
        <Label htmlFor={`${idPrefix}-category`}>Category</Label>
        <Controller
          control={form.control}
          name="category_id"
          render={({ field }) => (
            <>
              <CategorySelect
                id={`${idPrefix}-category`}
                value={field.value}
                categories={categories}
                onChange={field.onChange}
              />
              {hiddenCategoryIDs(categories).has(field.value) ? (
                <p className="text-sm text-muted-foreground">
                  This category is hidden, so shoppers cannot see or buy this product even when it is active.
                </p>
              ) : null}
            </>
          )}
        />
        {form.formState.errors.category_id ? (
          <p className="text-sm text-destructive">{form.formState.errors.category_id.message}</p>
        ) : null}
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor={`${idPrefix}-name`}>Name</Label>
          <Input id={`${idPrefix}-name`} {...form.register("name")} />
          {form.formState.errors.name ? (
            <p className="text-sm text-destructive">{form.formState.errors.name.message}</p>
          ) : null}
        </div>
        <div className="space-y-2">
          <Label htmlFor={`${idPrefix}-brand`}>Brand</Label>
          <Input id={`${idPrefix}-brand`} {...form.register("brand")} />
          {form.formState.errors.brand ? (
            <p className="text-sm text-destructive">{form.formState.errors.brand.message}</p>
          ) : null}
        </div>
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2">
          <Label htmlFor={`${idPrefix}-slug`}>Slug (optional)</Label>
          <Input id={`${idPrefix}-slug`} {...form.register("slug")} />
        </div>
        <div className="space-y-2">
          <Label htmlFor={`${idPrefix}-price`}>Base price (IDR)</Label>
          <Input
            id={`${idPrefix}-price`}
            type="number"
            {...form.register("base_price", { valueAsNumber: true })}
          />
          {form.formState.errors.base_price ? (
            <p className="text-sm text-destructive">{form.formState.errors.base_price.message}</p>
          ) : null}
        </div>
      </div>
      <div className="space-y-2">
        <Label htmlFor={`${idPrefix}-description`}>Description</Label>
        <Textarea id={`${idPrefix}-description`} rows={5} {...form.register("description")} />
        {form.formState.errors.description ? (
          <p className="text-sm text-destructive">{form.formState.errors.description.message}</p>
        ) : null}
      </div>
      {showActiveToggle ? (
        <label className="flex items-center gap-2 text-sm">
          <input type="checkbox" {...form.register("is_active")} />
          Active in public catalog
        </label>
      ) : null}
    </>
  );
}
