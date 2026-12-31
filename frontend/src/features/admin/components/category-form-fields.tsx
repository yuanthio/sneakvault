"use client";

import { Controller, type UseFormReturn } from "react-hook-form";

import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";

import { storefrontHint } from "../category-form";
import type { CategoryValues } from "../schemas";

const TEXT_FIELDS = [
  { name: "name", label: "Name" },
  { name: "slug", label: "Slug (optional)" },
  { name: "description", label: "Description" },
] as const;

export function CategoryFormFields({ form }: { form: UseFormReturn<CategoryValues> }) {
  return (
    <>
      {TEXT_FIELDS.map(({ name, label }) => {
        const id = `category-${name}`;
        const error = form.formState.errors[name]?.message;
        return (
          <div key={name} className="space-y-2">
            <Label htmlFor={id}>{label}</Label>
            <Input
              id={id}
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? `${id}-error` : undefined}
              {...form.register(name)}
            />
            {error ? (
              <p id={`${id}-error`} className="text-sm text-destructive">
                {error}
              </p>
            ) : null}
          </div>
        );
      })}
      <Controller
        control={form.control}
        name="is_storefront"
        render={({ field }) => (
          <div className="flex items-start justify-between gap-4 border border-border p-3">
            <div className="space-y-1.5">
              <Label id="category-storefront-label" htmlFor="category-storefront">
                Show on storefront
              </Label>
              <p id="category-storefront-hint" className="text-sm text-muted-foreground">
                {storefrontHint(field.value)}
              </p>
            </div>
            <Switch
              id="category-storefront"
              aria-labelledby="category-storefront-label"
              aria-describedby="category-storefront-hint"
              checked={field.value}
              onCheckedChange={(checked) => field.onChange(checked)}
              onBlur={field.onBlur}
            />
          </div>
        )}
      />
    </>
  );
}
