import { Suspense } from "react";

import { ProductsAdmin } from "@/features/admin";
import { AdminListSkeleton } from "@/features/admin/components/admin-list-skeleton";

export default function AdminProductsPage() {
  return (
    <Suspense fallback={<AdminListSkeleton withPhoto />}>
      <ProductsAdmin />
    </Suspense>
  );
}
