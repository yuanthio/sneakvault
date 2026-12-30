import type { ReactNode } from "react";
import { Suspense } from "react";

import { SiteFooter } from "@/features/auth/components/site-footer";
import { SiteHeader } from "@/features/auth";

export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col">
      <Suspense fallback={<div className="h-[6.5rem] border-b md:h-[3.8rem] border-border bg-white" />}>
        <SiteHeader />
      </Suspense>
      <div id="site-content" className="flex-1">
        {children}
      </div>
      <Suspense fallback={null}>
        <SiteFooter />
      </Suspense>
    </div>
  );
}
