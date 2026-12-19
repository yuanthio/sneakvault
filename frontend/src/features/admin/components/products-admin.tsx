"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useState } from "react";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";

import {
  useAdminCategoriesQuery,
  useAdminProductsQuery,
  useCreateProductMutation,
  useDeactivateProductMutation,
  useReactivateProductMutation,
} from "../hooks";
import { productSchema, type ProductValues } from "../schemas";

export function ProductsAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const [page, setPage] = useState(1);
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const productsQuery = useAdminProductsQuery(page, Boolean(accessToken));
  const createMutation = useCreateProductMutation();
  const deactivateMutation = useDeactivateProductMutation();
  const reactivateMutation = useReactivateProductMutation();
  const form = useForm<ProductValues>({
    resolver: zodResolver(productSchema),
    defaultValues: {
      category_id: "",
      name: "",
      slug: "",
      brand: "SneakVault",
      description: "",
      base_price: 0,
      is_active: true,
    },
  });

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Products
        </h1>
      </FadeIn>

      <form
        className="grid max-w-2xl gap-4 border border-border bg-white p-6"
        onSubmit={form.handleSubmit((values) =>
          createMutation.mutate(
            {
              ...values,
              slug: values.slug || undefined,
              description: values.description || "",
            },
            { onSuccess: () => form.reset({ ...form.getValues(), name: "", slug: "", description: "" }) },
          ),
        )}
      >
        <div className="space-y-2">
          <Label htmlFor="product-category">Category</Label>
          <select
            id="product-category"
            className="h-8 w-full rounded-lg border border-border bg-background px-2 text-sm"
            {...form.register("category_id")}
          >
            <option value="">Select category</option>
            {categoriesQuery.data?.map((category) => (
              <option key={category.id} value={category.id}>
                {category.name}
              </option>
            ))}
          </select>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="product-name">Name</Label>
            <Input id="product-name" {...form.register("name")} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-brand">Brand</Label>
            <Input id="product-brand" {...form.register("brand")} />
          </div>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="product-slug">Slug (optional)</Label>
            <Input id="product-slug" {...form.register("slug")} />
          </div>
          <div className="space-y-2">
            <Label htmlFor="product-price">Base price (IDR)</Label>
            <Input id="product-price" type="number" {...form.register("base_price", { valueAsNumber: true })} />
          </div>
        </div>
        <div className="space-y-2">
          <Label htmlFor="product-description">Description</Label>
          <Input id="product-description" {...form.register("description")} />
        </div>
        {form.formState.errors.category_id ||
        form.formState.errors.name ||
        form.formState.errors.brand ||
        form.formState.errors.base_price ? (
          <p className="text-sm text-destructive">
            {form.formState.errors.category_id?.message ||
              form.formState.errors.name?.message ||
              form.formState.errors.brand?.message ||
              form.formState.errors.base_price?.message}
          </p>
        ) : null}
        {createMutation.isError ? (
          <p className="text-sm text-destructive">{getErrorMessage(createMutation.error)}</p>
        ) : null}
        <Button type="submit" disabled={createMutation.isPending}>
          Add product
        </Button>
      </form>

      {reactivateMutation.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(reactivateMutation.error)}</p>
      ) : null}
      <div className="space-y-3">
        {productsQuery.data?.items.map((product) => (
          <div key={product.id} className="flex flex-col gap-3 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <div className="flex items-center gap-2">
                <p className="font-medium">{product.name}</p>
                {!product.is_active ? <Badge variant="secondary">Inactive</Badge> : null}
              </div>
              <p className="text-sm text-muted-foreground">
                {product.brand} · {formatIDR(product.base_price)} · stock {product.total_stock}
              </p>
            </div>
            <div className="flex gap-2">
              <Link
                href={`/admin/products/${product.id}`}
                className={buttonVariants({ variant: "outline", size: "sm" })}
              >
                Manage
              </Link>
              {product.is_active ? (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => deactivateMutation.mutate(product.id)}
                >
                  Deactivate
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={reactivateMutation.isPending}
                  onClick={() => reactivateMutation.mutate(product.id)}
                >
                  Reactivate
                </Button>
              )}
            </div>
          </div>
        ))}
      </div>
      <PageControls
        page={productsQuery.data?.meta?.page ?? page}
        totalPages={productsQuery.data?.meta?.total_pages ?? 1}
        disabled={productsQuery.isFetching}
        onPageChange={setPage}
      />
    </div>
  );
}
