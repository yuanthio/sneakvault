"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";

import { hiddenCategoryIDs } from "../category-label";
import { deactivateProductConfirm } from "../confirm";
import {
  useAdminCategoriesQuery,
  useAdminProductsQuery,
  useCreateProductMutation,
  useDeactivateProductMutation,
  useReactivateProductMutation,
} from "../hooks";
import { productDetailPath } from "../list-media";
import {
  DEFAULT_ADMIN_PRODUCT_FILTERS,
  adminProductCountLabel,
  adminProductPageFallback,
  adminProductsPagePath,
  changeAdminProductFilters,
  hasAdminProductFilters,
  parseAdminProductFilters,
  type AdminProductFilters,
} from "../product-filters";
import { productSchema, type ProductValues } from "../schemas";
import { AdminListSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";
import { ProductFormFields } from "./product-form-fields";
import { ProductTableFilters } from "./product-table-filters";
import { ProductsTable } from "./products-table";

// Filters live in the URL so they survive a trip to a product's detail page.
// The native history API updates them without a server round trip.
function showFilters(filters: AdminProductFilters) {
  window.history.replaceState(null, "", adminProductsPagePath(filters));
}

const emptyProduct: ProductValues = {
  category_id: "",
  name: "",
  slug: "",
  brand: "SneakVault",
  description: "",
  base_price: 0,
  is_active: true,
};

export function ProductsAdmin() {
  const router = useRouter();
  const accessToken = useAuthStore((state) => state.accessToken);
  const searchParams = useSearchParams();
  const query = searchParams.toString();
  const filters = useMemo(() => parseAdminProductFilters(new URLSearchParams(query)), [query]);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<{ id: string; name: string } | null>(null);
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const productsQuery = useAdminProductsQuery(filters, Boolean(accessToken));
  const hiddenCategories = useMemo(() => hiddenCategoryIDs(categoriesQuery.data), [categoriesQuery.data]);
  const products = productsQuery.data?.items ?? [];
  const meta = productsQuery.data?.meta;
  const fallbackPage = productsQuery.isPlaceholderData
    ? null
    : adminProductPageFallback(filters.page, meta?.total_pages);

  useEffect(() => {
    if (fallbackPage !== null) {
      showFilters({ ...filters, page: fallbackPage });
    }
  }, [fallbackPage, filters]);
  const createMutation = useCreateProductMutation();
  const deactivateMutation = useDeactivateProductMutation();
  const reactivateMutation = useReactivateProductMutation();
  const form = useForm<ProductValues>({
    resolver: zodResolver(productSchema),
    defaultValues: emptyProduct,
  });

  const closeDialog = () => {
    setDialogOpen(false);
    form.reset(emptyProduct);
    createMutation.reset();
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
            Products
          </h1>
          <Button type="button" onClick={() => setDialogOpen(true)}>
            Add product
          </Button>
        </div>
      </FadeIn>

      <Dialog
        open={dialogOpen}
        onOpenChange={(open) => {
          if (open) {
            setDialogOpen(true);
            return;
          }
          if (createMutation.isPending) {
            return;
          }
          closeDialog();
        }}
      >
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg" showCloseButton={!createMutation.isPending}>
          <DialogHeader>
            <DialogTitle>Add product</DialogTitle>
            <DialogDescription>
              After the product is created, you will continue on its detail page to add sizes and photos.
            </DialogDescription>
          </DialogHeader>
          <form
            className="grid gap-4"
            onSubmit={form.handleSubmit((values) =>
              createMutation.mutate(
                {
                  ...values,
                  slug: values.slug || undefined,
                  description: values.description,
                },
                {
                  onSuccess: (product) => {
                    const path = productDetailPath(product.id);
                    toast.success("Product created");
                    closeDialog();
                    if (!path) {
                      toast.error("Product was created, but the detail page could not be opened.");
                      return;
                    }
                    router.push(path);
                  },
                  onError: (error) => toast.error(getErrorMessage(error, "Unable to create product")),
                },
              ),
            )}
          >
            <ProductFormFields form={form} categories={categoriesQuery.data} idPrefix="product" />
            <DialogFooter>
              <Button type="button" variant="outline" disabled={createMutation.isPending} onClick={closeDialog}>
                Cancel
              </Button>
              <Button type="submit" disabled={createMutation.isPending}>
                Add product
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <div className="space-y-4">
        <ProductTableFilters
          filters={filters}
          categories={categoriesQuery.data}
          onChange={(patch) => showFilters(changeAdminProductFilters(filters, patch))}
          onClear={() => showFilters(DEFAULT_ADMIN_PRODUCT_FILTERS)}
        />

        {categoriesQuery.isError ? (
          <p className="text-sm text-destructive" role="alert">
            {getErrorMessage(categoriesQuery.error, "Unable to load categories")}
          </p>
        ) : null}
        {productsQuery.isLoading ? <AdminListSkeleton withPhoto /> : null}
        {productsQuery.isError ? (
          <div className="flex flex-wrap items-center gap-3" role="alert">
            <p className="text-sm text-destructive">
              {getErrorMessage(productsQuery.error, "Unable to load products")}
            </p>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={productsQuery.isFetching}
              onClick={() => void productsQuery.refetch()}
            >
              Try again
            </Button>
          </div>
        ) : null}

        {meta ? (
          <p className="text-sm text-muted-foreground" role="status">
            {adminProductCountLabel(meta.total_items)}
            {productsQuery.isFetching ? " · updating" : ""}
          </p>
        ) : null}

        {products.length > 0 ? (
          <ProductsTable
            products={products}
            hiddenCategories={hiddenCategories}
            stale={productsQuery.isPlaceholderData}
            busy={reactivateMutation.isPending || deactivateMutation.isPending}
            onDeactivate={(product) => setPendingDeactivate({ id: product.id, name: product.name })}
            onReactivate={(product) =>
              reactivateMutation.mutate(product.id, {
                onSuccess: () =>
                  toast.success(
                    hiddenCategories.has(product.category_id)
                      ? "Product reactivated. It stays hidden while its category is hidden."
                      : "Product reactivated",
                  ),
                onError: (error) => toast.error(getErrorMessage(error, "Unable to reactivate product")),
              })
            }
          />
        ) : null}

        {productsQuery.isSuccess && products.length === 0 && fallbackPage === null ? (
          <p className="border border-dashed border-border bg-white px-6 py-12 text-center text-sm text-muted-foreground">
            {hasAdminProductFilters(filters)
              ? "No products match these filters."
              : "No products yet. Add your first product to get started."}
          </p>
        ) : null}

        {fallbackPage === null ? (
          <PageControls
            page={meta?.page ?? filters.page}
            totalPages={meta?.total_pages ?? 1}
            disabled={productsQuery.isFetching}
            onPageChange={(page) => showFilters({ ...filters, page })}
          />
        ) : null}
      </div>

      <ConfirmActionDialog
        open={pendingDeactivate !== null}
        copy={pendingDeactivate ? deactivateProductConfirm(pendingDeactivate.name) : null}
        pending={deactivateMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingDeactivate(null);
          }
        }}
        onConfirm={() => {
          if (!pendingDeactivate) {
            return;
          }
          deactivateMutation.mutate(pendingDeactivate.id, {
            onSuccess: () => {
              toast.success("Product deactivated");
              setPendingDeactivate(null);
            },
            onError: (error) => toast.error(getErrorMessage(error, "Unable to deactivate product")),
          });
        }}
      />
    </div>
  );
}
