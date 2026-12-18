import { AuthGuard } from "@/features/auth";
import { CheckoutView } from "@/features/checkout";

export default function CheckoutPage() {
  return (
    <AuthGuard>
      <main className="mx-auto w-full max-w-3xl px-6 py-12 sm:px-10">
        <CheckoutView />
      </main>
    </AuthGuard>
  );
}
