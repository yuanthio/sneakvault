import { Suspense } from "react";

import { ReturnsAdmin } from "@/features/admin";
import { AdminListSkeleton } from "@/features/admin/components/admin-list-skeleton";

export default function AdminReturnsPage() {
  return (
    <Suspense fallback={<AdminListSkeleton />}>
      <ReturnsAdmin />
    </Suspense>
  );
}
