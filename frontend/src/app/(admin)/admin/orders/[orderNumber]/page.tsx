import { OrderAdminDetail } from "@/features/admin";

type AdminOrderPageProps = {
  params: Promise<{ orderNumber: string }>;
};

export default async function AdminOrderPage({ params }: AdminOrderPageProps) {
  const { orderNumber } = await params;
  return <OrderAdminDetail orderNumber={decodeURIComponent(orderNumber)} />;
}
