"use client";

import { FadeIn } from "@/components/motion/fade-in";
import { useAuthStore } from "@/features/auth";

import { useAdminOrdersQuery, useAdminProductsQuery } from "../hooks";
import { AdminNav } from "./admin-nav";

export function AdminDashboard() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const productsQuery = useAdminProductsQuery(1, Boolean(accessToken));
  const ordersQuery = useAdminOrdersQuery(1, Boolean(accessToken));

  return (
    <main className="mx-auto w-full max-w-6xl space-y-8 px-6 py-12 sm:px-10">
      <FadeIn>
        <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">Store</p>
        <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Admin
        </h1>
        <p className="mt-2 max-w-xl text-sm text-muted-foreground">
          Manage categories, products, size stock, and uploaded photography.
        </p>
      </FadeIn>
      <AdminNav />
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="border border-border bg-white p-6">
          <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">Products</p>
          <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold">
            {productsQuery.data?.meta?.total_items ?? productsQuery.data?.items.length ?? "—"}
          </p>
        </div>
        <div className="border border-border bg-white p-6">
          <p className="text-xs uppercase tracking-[0.18em] text-muted-foreground">Orders</p>
          <p className="mt-2 font-[family-name:var(--font-display)] text-3xl font-bold">
            {ordersQuery.data?.meta?.total_items ?? ordersQuery.data?.items.length ?? "—"}
          </p>
        </div>
      </div>
    </main>
  );
}
