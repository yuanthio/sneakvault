"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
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
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";

import { deleteCategoryConfirm } from "../confirm";
import {
  useAdminCategoriesQuery,
  useCreateCategoryMutation,
  useDeleteCategoryMutation,
  useUpdateCategoryMutation,
} from "../hooks";
import { categorySchema, type CategoryValues } from "../schemas";
import { AdminListSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";

const emptyCategory: CategoryValues = { name: "", slug: "", description: "" };

export function CategoriesAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const createMutation = useCreateCategoryMutation();
  const updateMutation = useUpdateCategoryMutation();
  const deleteMutation = useDeleteCategoryMutation();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [pendingDelete, setPendingDelete] = useState<{ id: string; name: string } | null>(null);
  const form = useForm<CategoryValues>({
    resolver: zodResolver(categorySchema),
    defaultValues: emptyCategory,
  });
  const editingCategory = categoriesQuery.data?.find((category) => category.id === editingId);
  const busy = createMutation.isPending || updateMutation.isPending || deleteMutation.isPending;

  const closeDialog = () => {
    setDialogOpen(false);
    setEditingId(null);
    form.reset(emptyCategory);
    createMutation.reset();
    updateMutation.reset();
  };

  const openCreate = () => {
    setEditingId(null);
    form.reset(emptyCategory);
    setDialogOpen(true);
  };

  const startEdit = (category: { id: string; name: string; slug: string; description: string }) => {
    setEditingId(category.id);
    form.reset({
      name: category.name,
      slug: category.slug,
      description: category.description ?? "",
    });
    setDialogOpen(true);
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
            Categories
          </h1>
          <Button type="button" onClick={openCreate}>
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
          if (createMutation.isPending || updateMutation.isPending) {
            return;
          }
          closeDialog();
        }}
      >
        <DialogContent className="sm:max-w-lg" showCloseButton={!createMutation.isPending && !updateMutation.isPending}>
          <DialogHeader>
            <DialogTitle>{editingCategory ? `Edit ${editingCategory.name}` : "Add category"}</DialogTitle>
            <DialogDescription>
              {editingCategory ? "Update the fields below, then save." : "Create a catalog category."}
            </DialogDescription>
          </DialogHeader>
          <form
            className="grid gap-4"
            onSubmit={form.handleSubmit((values) => {
              if (editingId) {
                updateMutation.mutate(
                  { id: editingId, payload: values },
                  {
                    onSuccess: () => {
                      toast.success("Category updated");
                      closeDialog();
                    },
                    onError: (error) => toast.error(getErrorMessage(error, "Unable to update category")),
                  },
                );
                return;
              }
              createMutation.mutate(values, {
                onSuccess: () => {
                  toast.success("Category created");
                  closeDialog();
                },
                onError: (error) => toast.error(getErrorMessage(error, "Unable to create category")),
              });
            })}
          >
            <div className="space-y-2">
              <Label htmlFor="category-name">Name</Label>
              <Input id="category-name" {...form.register("name")} />
              {form.formState.errors.name ? (
                <p className="text-sm text-destructive">{form.formState.errors.name.message}</p>
              ) : null}
            </div>
            <div className="space-y-2">
              <Label htmlFor="category-slug">Slug (optional)</Label>
              <Input id="category-slug" {...form.register("slug")} />
            </div>
            <div className="space-y-2">
              <Label htmlFor="category-description">Description</Label>
              <Input id="category-description" {...form.register("description")} />
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={createMutation.isPending || updateMutation.isPending}
                onClick={closeDialog}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={busy}>
                {editingId ? "Save category" : "Add category"}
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

      <div className="space-y-3">
        {categoriesQuery.data?.map((category) => (
          <div key={category.id} className="flex items-center justify-between border border-border bg-white p-4">
            <div>
              <p className="font-medium">{category.name}</p>
              <p className="text-sm text-muted-foreground">{category.slug}</p>
            </div>
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => startEdit(category)}>
                Edit
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={busy}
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
              if (editingId === pendingDelete.id) {
                closeDialog();
              }
            },
            onError: (error) => toast.error(getErrorMessage(error, "Unable to delete category")),
          });
        }}
      />
    </div>
  );
}
