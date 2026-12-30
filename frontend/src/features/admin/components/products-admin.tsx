"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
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
import { formatIDR } from "@/lib/format";

import { deactivateProductConfirm } from "../confirm";
import {
  useAdminCategoriesQuery,
  useAdminProductsQuery,
  useCreateProductMutation,
  useDeactivateProductMutation,
  useReactivateProductMutation,
} from "../hooks";
import { productDetailPath } from "../list-media";
import { productSchema, type ProductValues } from "../schemas";
import { AdminListSkeleton } from "./admin-list-skeleton";
import { AdminProductThumb } from "./admin-product-thumb";
import { ConfirmActionDialog } from "./confirm-action-dialog";
import { ProductFormFields } from "./product-form-fields";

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
  const [page, setPage] = useState(1);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<{ id: string; name: string } | null>(null);
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const productsQuery = useAdminProductsQuery(page, Boolean(accessToken));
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

      {productsQuery.isLoading ? <AdminListSkeleton withPhoto /> : null}
      {productsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(productsQuery.error, "Unable to load products")}
        </p>
      ) : null}

      <div className="space-y-3">
        {productsQuery.data?.items.map((product) => {
          const detailPath = productDetailPath(product.id);
          return (
          <div
            key={product.id}
            className="flex flex-col gap-3 border border-border bg-white p-4 sm:flex-row sm:items-center sm:justify-between"
          >
            <div className="flex items-center gap-3">
              <AdminProductThumb src={product.primary_image} alt={product.name} />
              <div>
                <div className="flex items-center gap-2">
                  <p className="font-medium">{product.name}</p>
                  {!product.is_active ? <Badge variant="secondary">Inactive</Badge> : null}
                </div>
                <p className="text-sm text-muted-foreground">
                  {product.brand} · {formatIDR(product.base_price)} · stock {product.total_stock}
                </p>
              </div>
            </div>
            <div className="flex gap-2">
              {detailPath ? (
                <Link href={detailPath} className={buttonVariants({ variant: "outline", size: "sm" })}>
                  Manage
                </Link>
              ) : null}
              {product.is_active ? (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setPendingDeactivate({ id: product.id, name: product.name })}
                >
                  Deactivate
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={reactivateMutation.isPending}
                  onClick={() =>
                    reactivateMutation.mutate(product.id, {
                      onSuccess: () => toast.success("Product reactivated"),
                      onError: (error) => toast.error(getErrorMessage(error, "Unable to reactivate product")),
                    })
                  }
                >
                  Reactivate
                </Button>
              )}
            </div>
          </div>
          );
        })}
      </div>
      <PageControls
        page={productsQuery.data?.meta?.page ?? page}
        totalPages={productsQuery.data?.meta?.total_pages ?? 1}
        disabled={productsQuery.isFetching}
        onPageChange={setPage}
      />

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
