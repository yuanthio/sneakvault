import { AdminGuard, OrdersAdmin } from "@/features/admin";

export default function AdminOrdersPage() {
  return (
    <AdminGuard>
      <OrdersAdmin />
    </AdminGuard>
  );
}
