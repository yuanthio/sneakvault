import type { ReactNode } from "react";

import { AccountNav } from "@/features/auth/components/account-nav";
import { AuthGuard } from "@/features/auth";

export default function AccountLayout({ children }: { children: ReactNode }) {
  return (
    <AuthGuard>
      <AccountNav />
      {children}
    </AuthGuard>
  );
}
