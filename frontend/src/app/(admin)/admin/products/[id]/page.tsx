import { ProductAdminDetail } from "@/features/admin";

type AdminProductPageProps = {
  params: Promise<{ id: string }>;
};

export default async function AdminProductPage({ params }: AdminProductPageProps) {
  const { id } = await params;
  return <ProductAdminDetail productId={id} />;
}
