"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Image from "next/image";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { resolveProductImageSrc } from "@/lib/product-image";

import { deactivateProductConfirm, deleteProductImageConfirm } from "../confirm";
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
import { AdminPageSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";
import { ProductFormFields } from "./product-form-fields";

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
  const [pendingImageDelete, setPendingImageDelete] = useState<string | null>(null);
  const [pendingDeactivate, setPendingDeactivate] = useState<ProductValues | null>(null);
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

  const saveProduct = (values: ProductValues) => {
    updateProductMutation.mutate(
      {
        ...values,
        slug: values.slug || undefined,
        description: values.description,
      },
      {
        onSuccess: () => {
          toast.success(values.is_active ? "Product saved" : "Product deactivated");
          setPendingDeactivate(null);
        },
        onError: (error) => toast.error(getErrorMessage(error, "Unable to save product")),
      },
    );
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
          {product?.name ?? "Product"}
        </h1>
      </FadeIn>

      {productQuery.isLoading ? <AdminPageSkeleton /> : null}
      {productQuery.isError ? (
        <p className="text-sm text-destructive">{getErrorMessage(productQuery.error)}</p>
      ) : null}

      {product ? (
        <>
          <form
            className="grid max-w-2xl gap-4 border border-border bg-white p-6"
            onSubmit={productForm.handleSubmit((values) => {
              if (isActive && !values.is_active) {
                setPendingDeactivate(values);
                return;
              }
              saveProduct(values);
            })}
          >
            <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">Product details</h2>
            <ProductFormFields
              form={productForm}
              categories={categoriesQuery.data}
              idPrefix="edit-product"
              showActiveToggle
            />
            <div className="flex flex-wrap gap-2">
              <Button type="submit" disabled={updateProductMutation.isPending}>
                Save product
              </Button>
              {!isActive ? (
                <Button
                  type="button"
                  variant="outline"
                  disabled={reactivateMutation.isPending}
                  onClick={() =>
                    reactivateMutation.mutate(productId, {
                      onSuccess: () => toast.success("Product reactivated"),
                      onError: (error) => toast.error(getErrorMessage(error, "Unable to reactivate product")),
                    })
                  }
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
                    <Image
                      src={resolveProductImageSrc(image.image_url)}
                      alt={product.name}
                      fill
                      className="object-cover"
                      sizes="96px"
                    />
                  </div>
                  {image.is_primary ? (
                    <p className="text-xs font-medium uppercase tracking-[0.14em] text-muted-foreground">Primary</p>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={setPrimaryMutation.isPending}
                      onClick={() =>
                        setPrimaryMutation.mutate(image.id, {
                          onSuccess: () => toast.success("Primary photo updated"),
                          onError: (error) => toast.error(getErrorMessage(error, "Unable to set primary photo")),
                        })
                      }
                    >
                      Set as primary
                    </Button>
                  )}
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={deleteImageMutation.isPending}
                    onClick={() => setPendingImageDelete(image.id)}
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
                  uploadMutation.mutate(
                    { file, isPrimary: product.images.length === 0 },
                    {
                      onSuccess: () => {
                        toast.success("Photo uploaded");
                        setFile(null);
                      },
                      onError: (uploadError) => toast.error(getErrorMessage(uploadError, "Unable to upload photo")),
                    },
                  );
                }}
              >
                Upload image
              </Button>
            </div>
            {fileError ? <p className="text-sm text-destructive">{fileError}</p> : null}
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
                    updateVariantMutation.mutate(
                      {
                        variantId: variant.id,
                        payload: { size: variant.size, sku: variant.sku, stock },
                      },
                      {
                        onSuccess: () => toast.success(`Stock updated for size ${variant.size}`),
                        onError: (error) => toast.error(getErrorMessage(error, "Unable to update stock")),
                      },
                    )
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
                  {
                    onSuccess: () => {
                      toast.success("Size added");
                      variantForm.reset();
                    },
                    onError: (error) => toast.error(getErrorMessage(error, "Unable to add size")),
                  },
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
            {variantForm.formState.errors.size || variantForm.formState.errors.sku || variantForm.formState.errors.stock ? (
              <p className="text-sm text-destructive">
                {variantForm.formState.errors.size?.message ||
                  variantForm.formState.errors.sku?.message ||
                  variantForm.formState.errors.stock?.message}
              </p>
            ) : null}
          </section>
        </>
      ) : null}

      <ConfirmActionDialog
        open={pendingImageDelete !== null}
        copy={pendingImageDelete ? deleteProductImageConfirm() : null}
        pending={deleteImageMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingImageDelete(null);
          }
        }}
        onConfirm={() => {
          if (!pendingImageDelete) {
            return;
          }
          deleteImageMutation.mutate(pendingImageDelete, {
            onSuccess: () => {
              toast.success("Photo deleted");
              setPendingImageDelete(null);
            },
            onError: (error) => toast.error(getErrorMessage(error, "Unable to delete photo")),
          });
        }}
      />
      <ConfirmActionDialog
        open={pendingDeactivate !== null}
        copy={product ? deactivateProductConfirm(product.name) : null}
        pending={updateProductMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingDeactivate(null);
          }
        }}
        onConfirm={() => {
          if (!pendingDeactivate) {
            return;
          }
          saveProduct(pendingDeactivate);
        }}
      />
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
  const [nextStock, setNextStock] = useState(String(stock));
  const [stockError, setStockError] = useState<string | null>(null);

  useEffect(() => {
    setNextStock(String(stock));
    setStockError(null);
  }, [stock]);

  const saveStock = () => {
    if (!/^\d+$/.test(nextStock.trim())) {
      setStockError("Stock must be a whole number of 0 or more");
      return;
    }
    setStockError(null);
    onSave(Number(nextStock));
  };

  return (
    <div className="space-y-2">
      <div className="grid items-end gap-3 sm:grid-cols-[1fr_1fr_120px_auto]">
        <p className="text-sm">EU {size}</p>
        <p className="text-sm text-muted-foreground">{sku}</p>
        <Input
          aria-label={`Stock for size ${size}`}
          inputMode="numeric"
          value={nextStock}
          onChange={(event) => {
            setNextStock(event.target.value);
            setStockError(null);
          }}
        />
        <Button type="button" variant="outline" size="sm" disabled={disabled} onClick={saveStock}>
          Update stock
        </Button>
      </div>
      {stockError ? <p className="text-sm text-destructive">{stockError}</p> : null}
    </div>
  );
}
