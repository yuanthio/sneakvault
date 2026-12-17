import type { ReactNode } from "react";

import { SiteHeader } from "@/features/auth";

export default function SiteLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-screen">
      <SiteHeader />
      <div id="site-content">{children}</div>
    </div>
  );
}
