import { AuthGuard } from "@/features/auth";
import { OrderDetailPanel } from "@/features/orders";

type OrderDetailPageProps = {
  params: Promise<{ orderNumber: string }>;
};

export default async function OrderDetailPage({ params }: OrderDetailPageProps) {
  const { orderNumber } = await params;
  return (
    <AuthGuard>
      <main className="mx-auto w-full max-w-3xl px-6 py-12 sm:px-10">
        <OrderDetailPanel orderNumber={decodeURIComponent(orderNumber)} />
      </main>
    </AuthGuard>
  );
}
