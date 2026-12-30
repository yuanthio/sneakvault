import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

import { landingCatalogRedirectPath } from "@/features/catalog/routes";

function searchParamsRecord(searchParams: URLSearchParams): Record<string, string> {
  const params: Record<string, string> = {};
  searchParams.forEach((value, key) => {
    params[key] = value;
  });
  return params;
}

export function middleware(request: NextRequest) {
  if (request.nextUrl.pathname !== "/") {
    return NextResponse.next();
  }

  const catalogRedirect = landingCatalogRedirectPath(searchParamsRecord(request.nextUrl.searchParams));
  if (!catalogRedirect) {
    return NextResponse.next();
  }

  // Keep old catalog bookmarks on an internal /catalog URL with a real HTTP redirect.
  return NextResponse.redirect(new URL(catalogRedirect, request.url));
}

export const config = {
  matcher: ["/"],
};
