"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Image from "next/image";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { resolveProductImageSrc } from "@/lib/product-image";

import {
  useAdminCategoriesQuery,
  useAdminProductQuery,
  useCreateVariantMutation,
  useDeleteImageMutation,
  useReactivateProductMutation,
  useSetPrimaryImageMutation,
  useUpdateProductMutation,
  useUpdateVariantMutation,
  useUploadImageMutation,
} from "../hooks";
import { validateProductImageFile } from "../image-file";
import { productSchema, variantSchema, type ProductValues, type VariantValues } from "../schemas";

type ProductAdminDetailProps = {
  productId: string;
};

export function ProductAdminDetail({ productId }: ProductAdminDetailProps) {
  const accessToken = useAuthStore((state) => state.accessToken);
  const productQuery = useAdminProductQuery(productId, Boolean(accessToken));
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const updateProductMutation = useUpdateProductMutation(productId);
  const variantMutation = useCreateVariantMutation(productId);
  const updateVariantMutation = useUpdateVariantMutation(productId);
  const uploadMutation = useUploadImageMutation(productId);
  const deleteImageMutation = useDeleteImageMutation(productId);
  const setPrimaryMutation = useSetPrimaryImageMutation(productId);
  const reactivateMutation = useReactivateProductMutation();
  const [file, setFile] = useState<File | null>(null);
  const [fileError, setFileError] = useState<string | null>(null);
  const productForm = useForm<ProductValues>({
    resolver: zodResolver(productSchema),
    defaultValues: {
      category_id: "",
      name: "",
      slug: "",
      brand: "",
      description: "",
      base_price: 0,
      is_active: true,
    },
  });
  const variantForm = useForm<VariantValues>({
    resolver: zodResolver(variantSchema),
    defaultValues: { size: "", sku: "", stock: 0, price_override: "" },
  });

  const product = productQuery.data?.product;
  const isActive = productQuery.data?.is_active ?? true;

  useEffect(() => {
    if (!product) {
      return;
    }
    productForm.reset({
      category_id: product.category_id,
      name: product.name,
      slug: product.slug,
      brand: product.brand,
      description: product.description,
      base_price: product.base_price,
      is_active: isActive,
    });
  }, [product, isActive, productForm]);

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          {product?.name ?? "Product"}
        </h1>
      </FadeIn>

      {productQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(productQuery.error)}</p>
      ) : null}

      {product ? (
        <>
          <form
            className="grid max-w-2xl gap-4 border border-border bg-white p-6"
            onSubmit={productForm.handleSubmit((values) =>
              updateProductMutation.mutate({
                ...values,
                slug: values.slug || undefined,
                description: values.description || "",
              }),
            )}
          >
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Product details</h2>
            <div className="space-y-2">
              <Label htmlFor="edit-product-category">Category</Label>
              <select
                id="edit-product-category"
                className="h-8 w-full rounded-lg border border-border bg-background px-2 text-sm"
                {...productForm.register("category_id")}
              >
                {categoriesQuery.data?.map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.name}
                  </option>
                ))}
              </select>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="edit-product-name">Name</Label>
                <Input id="edit-product-name" {...productForm.register("name")} />
              </div>
              <div className="space-y-2">
                <Label htmlFor="edit-product-brand">Brand</Label>
                <Input id="edit-product-brand" {...productForm.register("brand")} />
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="edit-product-slug">Slug</Label>
                <Input id="edit-product-slug" {...productForm.register("slug")} />
              </div>
              <div className="space-y-2">
                <Label htmlFor="edit-product-price">Base price (IDR)</Label>
                <Input
                  id="edit-product-price"
                  type="number"
                  {...productForm.register("base_price", { valueAsNumber: true })}
                />
              </div>
            </div>
            <div className="space-y-2">
              <Label htmlFor="edit-product-description">Description</Label>
              <Input id="edit-product-description" {...productForm.register("description")} />
            </div>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" {...productForm.register("is_active")} />
              Active in public catalog
            </label>
            {productForm.formState.errors.category_id ||
            productForm.formState.errors.name ||
            productForm.formState.errors.brand ||
            productForm.formState.errors.base_price ? (
              <p className="text-sm text-destructive">
                {productForm.formState.errors.category_id?.message ||
                  productForm.formState.errors.name?.message ||
                  productForm.formState.errors.brand?.message ||
                  productForm.formState.errors.base_price?.message}
              </p>
            ) : null}
            {updateProductMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(updateProductMutation.error)}</p>
            ) : null}
            {reactivateMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(reactivateMutation.error)}</p>
            ) : null}
            <div className="flex flex-wrap gap-2">
              <Button type="submit" disabled={updateProductMutation.isPending}>
                Save product
              </Button>
              {!isActive ? (
                <Button
                  type="button"
                  variant="outline"
                  disabled={reactivateMutation.isPending}
                  onClick={() => reactivateMutation.mutate(productId)}
                >
                  Reactivate
                </Button>
              ) : null}
            </div>
          </form>

          <section className="space-y-4 border border-border bg-white p-6">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Images</h2>
            <div className="flex flex-wrap gap-3">
              {product.images.map((image) => (
                <div key={image.id} className="space-y-2">
                  <div className="relative h-28 w-24 overflow-hidden bg-[#dfe4ea]">
                    <Image src={resolveProductImageSrc(image.image_url)} alt={product.name} fill className="object-cover" sizes="96px" />
                  </div>
                  {image.is_primary ? (
                    <p className="text-xs font-medium uppercase tracking-[0.14em] text-muted-foreground">Primary</p>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={setPrimaryMutation.isPending}
                      onClick={() => setPrimaryMutation.mutate(image.id)}
                    >
                      Set as primary
                    </Button>
                  )}
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={deleteImageMutation.isPending}
                    onClick={() => deleteImageMutation.mutate(image.id)}
                  >
                    Delete
                  </Button>
                </div>
              ))}
            </div>
            <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
              <div className="space-y-2">
                <Label htmlFor="product-image">JPEG, PNG, or WebP up to 5MB</Label>
                <Input
                  id="product-image"
                  type="file"
                  accept="image/jpeg,image/png,image/webp"
                  onChange={(event) => {
                    const nextFile = event.target.files?.[0] ?? null;
                    setFile(nextFile);
                    setFileError(nextFile ? validateProductImageFile(nextFile) : null);
                  }}
                />
              </div>
              <Button
                type="button"
                disabled={!file || Boolean(fileError) || uploadMutation.isPending}
                onClick={() => {
                  if (!file) return;
                  const error = validateProductImageFile(file);
                  if (error) {
                    setFileError(error);
                    return;
                  }
                  uploadMutation.mutate({ file, isPrimary: product.images.length === 0 });
                }}
              >
                Upload image
              </Button>
            </div>
            {fileError ? <p className="text-sm text-destructive">{fileError}</p> : null}
            {uploadMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(uploadMutation.error)}</p>
            ) : null}
            {deleteImageMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(deleteImageMutation.error)}</p>
            ) : null}
            {setPrimaryMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(setPrimaryMutation.error)}</p>
            ) : null}
          </section>

          <section className="space-y-4 border border-border bg-white p-6">
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Size variants</h2>
            <div className="space-y-3">
              {product.variants.map((variant) => (
                <VariantStockRow
                  key={variant.id}
                  size={variant.size}
                  sku={variant.sku}
                  stock={variant.stock}
                  disabled={updateVariantMutation.isPending}
                  onSave={(stock) =>
                    updateVariantMutation.mutate({
                      variantId: variant.id,
                      payload: { size: variant.size, sku: variant.sku, stock },
                    })
                  }
                />
              ))}
            </div>
            <form
              className="grid gap-3 sm:grid-cols-4"
              onSubmit={variantForm.handleSubmit((values) =>
                variantMutation.mutate(
                  {
                    size: values.size,
                    sku: values.sku,
                    stock: values.stock,
                    price_override:
                      values.price_override === "" || values.price_override === undefined
                        ? null
                        : Number(values.price_override),
                  },
                  { onSuccess: () => variantForm.reset() },
                ),
              )}
            >
              <Input placeholder="Size" {...variantForm.register("size")} />
              <Input placeholder="SKU" {...variantForm.register("sku")} />
              <Input placeholder="Stock" type="number" {...variantForm.register("stock", { valueAsNumber: true })} />
              <Button type="submit" disabled={variantMutation.isPending}>
                Add size
              </Button>
            </form>
            {variantMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(variantMutation.error)}</p>
            ) : null}
            {updateVariantMutation.isError ? (
              <p className="text-sm text-destructive">{getErrorMessage(updateVariantMutation.error)}</p>
            ) : null}
          </section>
        </>
      ) : null}
    </div>
  );
}

function VariantStockRow({
  size,
  sku,
  stock,
  disabled,
  onSave,
}: {
  size: string;
  sku: string;
  stock: number;
  disabled: boolean;
  onSave: (stock: number) => void;
}) {
  const [nextStock, setNextStock] = useState(stock);

  useEffect(() => {
    setNextStock(stock);
  }, [stock]);

  return (
    <div className="grid items-end gap-3 sm:grid-cols-[1fr_1fr_120px_auto]">
      <p className="text-sm">EU {size}</p>
      <p className="text-sm text-muted-foreground">{sku}</p>
      <Input
        aria-label={`Stock for size ${size}`}
        type="number"
        min={0}
        value={nextStock}
        onChange={(event) => setNextStock(Number(event.target.value))}
      />
      <Button type="button" variant="outline" size="sm" disabled={disabled} onClick={() => onSave(nextStock)}>
        Update stock
      </Button>
    </div>
  );
}
