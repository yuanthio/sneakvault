import Link from "next/link";

import { Button } from "@/components/ui/button";
import { AuthGuard, CheckoutAddressSection } from "@/features/auth";

export default function CheckoutPage() {
  return (
    <AuthGuard>
      <main className="mx-auto w-full max-w-3xl px-6 py-12 sm:px-10">
        <CheckoutAddressSection />
        <div className="mt-8 flex flex-wrap gap-3">
          <Link href="/account/addresses">
            <Button type="button" variant="outline">
              Manage addresses
            </Button>
          </Link>
          <Button type="button" disabled>
            Pay with Midtrans (Phase 4+)
          </Button>
        </div>
      </main>
    </AuthGuard>
  );
}
