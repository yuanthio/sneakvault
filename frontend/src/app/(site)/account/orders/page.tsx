import { AuthGuard } from "@/features/auth";
import { OrdersPanel } from "@/features/orders";

export default function OrdersPage() {
  return (
    <AuthGuard>
      <main className="mx-auto w-full max-w-3xl px-6 py-12 sm:px-10">
        <OrdersPanel />
      </main>
    </AuthGuard>
  );
}
