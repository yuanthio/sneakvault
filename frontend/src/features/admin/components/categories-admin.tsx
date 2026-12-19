"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRef, useState } from "react";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";

import {
  useAdminCategoriesQuery,
  useCreateCategoryMutation,
  useDeleteCategoryMutation,
  useUpdateCategoryMutation,
} from "../hooks";
import { categorySchema, type CategoryValues } from "../schemas";
import { AdminNav } from "./admin-nav";

export function CategoriesAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const categoriesQuery = useAdminCategoriesQuery(Boolean(accessToken));
  const createMutation = useCreateCategoryMutation();
  const updateMutation = useUpdateCategoryMutation();
  const deleteMutation = useDeleteCategoryMutation();
  const [editingId, setEditingId] = useState<string | null>(null);
  const formRef = useRef<HTMLFormElement>(null);
  const form = useForm<CategoryValues>({
    resolver: zodResolver(categorySchema),
    defaultValues: { name: "", slug: "", description: "" },
  });
  const editingCategory = categoriesQuery.data?.find((category) => category.id === editingId);

  const resetForm = () => {
    setEditingId(null);
    form.reset({ name: "", slug: "", description: "" });
  };

  const startEdit = (category: { id: string; name: string; slug: string; description: string }) => {
    setEditingId(category.id);
    form.reset({
      name: category.name,
      slug: category.slug,
      description: category.description ?? "",
    });
    requestAnimationFrame(() => {
      formRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      form.setFocus("name");
    });
  };

  return (
    <main className="mx-auto w-full max-w-6xl space-y-8 px-6 py-12 sm:px-10">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Categories
        </h1>
      </FadeIn>
      <AdminNav />

      <form
        ref={formRef}
        className="grid max-w-xl gap-4 border border-border bg-white p-6"
        onSubmit={form.handleSubmit((values) => {
          if (editingId) {
            updateMutation.mutate(
              { id: editingId, payload: values },
              { onSuccess: resetForm },
            );
            return;
          }
          createMutation.mutate(values, { onSuccess: resetForm });
        })}
      >
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">
          {editingCategory ? `Edit ${editingCategory.name}` : "Add category"}
        </h2>
        {editingCategory ? (
          <p className="text-sm text-muted-foreground">Update the fields below, then save.</p>
        ) : null}
        <div className="space-y-2">
          <Label htmlFor="category-name">Name</Label>
          <Input id="category-name" {...form.register("name")} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="category-slug">Slug (optional)</Label>
          <Input id="category-slug" {...form.register("slug")} />
        </div>
        <div className="space-y-2">
          <Label htmlFor="category-description">Description</Label>
          <Input id="category-description" {...form.register("description")} />
        </div>
        {createMutation.isError || updateMutation.isError ? (
          <p className="text-sm text-destructive">
            {getErrorMessage(createMutation.error ?? updateMutation.error)}
          </p>
        ) : null}
        <div className="flex gap-2">
          <Button type="submit" disabled={createMutation.isPending || updateMutation.isPending}>
            {editingId ? "Save category" : "Add category"}
          </Button>
          {editingId ? (
            <Button type="button" variant="outline" onClick={resetForm}>
              Cancel
            </Button>
          ) : null}
        </div>
      </form>

      <div className="space-y-3">
        {categoriesQuery.data?.map((category) => (
          <div
            key={category.id}
            className={`flex items-center justify-between border bg-white p-4 ${
              editingId === category.id ? "border-foreground" : "border-border"
            }`}
          >
            <div>
              <p className="font-medium">{category.name}</p>
              <p className="text-sm text-muted-foreground">{category.slug}</p>
            </div>
            <div className="flex gap-2">
              <Button type="button" variant={editingId === category.id ? "default" : "outline"} onClick={() => startEdit(category)}>
                {editingId === category.id ? "Editing" : "Edit"}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={() => deleteMutation.mutate(category.id)}
                disabled={deleteMutation.isPending}
              >
                Delete
              </Button>
            </div>
          </div>
        ))}
      </div>
    </main>
  );
}
