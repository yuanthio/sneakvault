import { AdminGuard, CategoriesAdmin } from "@/features/admin";

export default function AdminCategoriesPage() {
  return (
    <AdminGuard>
      <CategoriesAdmin />
    </AdminGuard>
  );
}
