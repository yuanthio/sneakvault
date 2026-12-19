import { AdminGuard, ProductsAdmin } from "@/features/admin";

export default function AdminProductsPage() {
  return (
    <AdminGuard>
      <ProductsAdmin />
    </AdminGuard>
  );
}
