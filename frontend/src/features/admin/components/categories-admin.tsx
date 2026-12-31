"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { useAuthStore } from "@/features/auth";
import { getErrorCode, getErrorMessage } from "@/lib/errors";

import {
  EMPTY_CATEGORY_FORM,
  categoryDeleteErrorMessage,
  categoryFieldError,
  categoryFormValues,
  categoryPayload,
  categorySavedMessage,
  isCategoryHidden,
} from "../category-form";
import { deleteCategoryConfirm } from "../confirm";
import {
  useAdminCategoriesQuery,
  useCreateCategoryMutation,
  useDeleteCategoryMutation,
  useUpdateCategoryMutation,
} from "../hooks";
import { categorySchema, type CategoryValues } from "../schemas";
import type { AdminCategory } from "../types";
import { AdminListSkeleton } from "./admin-list-skeleton";
import { CategoryFormFields } from "./category-form-fields";
import { ConfirmActionDialog } from "./confirm-action-dialog";

export function CategoriesAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const createMutation = useCreateCategoryMutation();
  const updateMutation = useUpdateCategoryMutation();
  const deleteMutation = useDeleteCategoryMutation();
  const [dialogOpen, setDialogOpen] = useState(false);
  // Snapshot from when the form opened, so a background refetch cannot change
  // what counts as an edited switch.
  const [editing, setEditing] = useState<AdminCategory | null>(null);
  const [pendingDelete, setPendingDelete] = useState<{ id: string; name: string } | null>(null);
  const form = useForm<CategoryValues>({
    resolver: zodResolver(categorySchema),
    defaultValues: EMPTY_CATEGORY_FORM,
  });
  const saving = createMutation.isPending || updateMutation.isPending;
  const busy = saving || deleteMutation.isPending;

  const closeDialog = () => {
    setDialogOpen(false);
    setEditing(null);
    form.reset(EMPTY_CATEGORY_FORM);
    createMutation.reset();
    updateMutation.reset();
  };

  const openForm = (category: AdminCategory | null) => {
    setEditing(category);
    form.reset(category ? categoryFormValues(category) : EMPTY_CATEGORY_FORM);
    setDialogOpen(true);
  };

  const saveCategory = (values: CategoryValues) => {
    if (busy) {
      return;
    }
    const original = editing;
    const payload = categoryPayload(values, original);
    const callbacks = {
      onSuccess: (saved: AdminCategory) => {
        toast.success(categorySavedMessage(saved, original));
        closeDialog();
      },
      onError: (error: Error) => {
        const fieldError = categoryFieldError(getErrorCode(error));
        if (fieldError) {
          form.setError(fieldError.field, { message: fieldError.message }, { shouldFocus: true });
          return;
        }
        toast.error(getErrorMessage(error, original ? "Unable to update category" : "Unable to create category"));
      },
    };
    if (original) {
      updateMutation.mutate({ id: original.id, payload }, callbacks);
      return;
    }
    createMutation.mutate(payload, callbacks);
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
            Categories
          </h1>
          <Button type="button" onClick={() => openForm(null)}>
            Add category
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
          if (saving) {
            return;
          }
          closeDialog();
        }}
      >
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg" showCloseButton={!saving}>
          <DialogHeader>
            <DialogTitle>{editing ? `Edit ${editing.name}` : "Add category"}</DialogTitle>
            <DialogDescription>
              {editing ? "Update the fields below, then save." : "Create a catalog category."}
            </DialogDescription>
          </DialogHeader>
          <form className="grid gap-4" onSubmit={form.handleSubmit(saveCategory)}>
            <CategoryFormFields form={form} />
            <DialogFooter>
              <Button type="button" variant="outline" disabled={saving} onClick={closeDialog}>
                Cancel
              </Button>
              <Button type="submit" disabled={busy}>
                {editing ? "Save category" : "Add category"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {categoriesQuery.isLoading ? <AdminListSkeleton /> : null}
      {categoriesQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(categoriesQuery.error, "Unable to load categories")}
        </p>
      ) : null}
      {categoriesQuery.data?.length === 0 ? (
        <p className="text-sm text-muted-foreground">No categories yet.</p>
      ) : null}

      <div className="space-y-3">
        {categoriesQuery.data?.map((category) => (
          <div
            key={category.id}
            className="flex flex-wrap items-center justify-between gap-3 border border-border bg-white p-4"
          >
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <p className="font-medium break-words">{category.name}</p>
                {isCategoryHidden(category) ? (
                  <Badge variant="secondary">Hidden from storefront</Badge>
                ) : (
                  <Badge variant="outline">On storefront</Badge>
                )}
              </div>
              <p className="text-sm break-words text-muted-foreground">{category.slug}</p>
            </div>
            <div className="flex gap-2">
              <Button
                type="button"
                variant="outline"
                aria-label={`Edit ${category.name}`}
                onClick={() => openForm(category)}
              >
                Edit
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={busy}
                aria-label={`Delete ${category.name}`}
                onClick={() => setPendingDelete({ id: category.id, name: category.name })}
              >
                Delete
              </Button>
            </div>
          </div>
        ))}
      </div>

      <ConfirmActionDialog
        open={pendingDelete !== null}
        copy={pendingDelete ? deleteCategoryConfirm(pendingDelete.name) : null}
        pending={deleteMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingDelete(null);
          }
        }}
        onConfirm={() => {
          if (!pendingDelete) {
            return;
          }
          deleteMutation.mutate(pendingDelete.id, {
            onSuccess: () => {
              toast.success("Category deleted");
              setPendingDelete(null);
              if (editing?.id === pendingDelete.id) {
                closeDialog();
              }
            },
            onError: (error) =>
              toast.error(
                categoryDeleteErrorMessage(getErrorCode(error)) ??
                  getErrorMessage(error, "Unable to delete category"),
              ),
          });
        }}
      />
    </div>
  );
}
