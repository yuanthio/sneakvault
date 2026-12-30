import { Suspense } from "react";

import { OrdersAdmin } from "@/features/admin";
import { AdminListSkeleton } from "@/features/admin/components/admin-list-skeleton";

export default function AdminOrdersPage() {
  return (
    <Suspense fallback={<AdminListSkeleton withPhoto />}>
      <OrdersAdmin />
    </Suspense>
  );
}
