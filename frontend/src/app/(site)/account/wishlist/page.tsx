import { AuthGuard } from "@/features/auth";
import { WishlistPanel } from "@/features/wishlist";

export default function WishlistPage() {
  return (
    <AuthGuard>
      <WishlistPanel />
    </AuthGuard>
  );
}
