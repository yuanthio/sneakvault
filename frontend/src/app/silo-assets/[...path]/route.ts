import { NextRequest, NextResponse } from "next/server";

type SiloAssetRouteProps = {
  params: Promise<{ path: string[] }>;
};

// Runtime proxy so next/image can load Silo objects from inside Docker Compose.
export async function GET(_request: NextRequest, { params }: SiloAssetRouteProps) {
  const { path } = await params;
  if (path.length === 0 || path.some((segment) => segment === ".." || segment.includes("\\"))) {
    return NextResponse.json({ success: false, error: { message: "invalid object path" } }, { status: 400 });
  }

  const origin = (process.env.SILO_INTERNAL_ORIGIN ?? "http://localhost:9000").replace(/\/$/, "");
  const objectURL = `${origin}/${path.map(encodeURIComponent).join("/")}`;

  try {
    const upstream = await fetch(objectURL, { cache: "no-store" });
    if (!upstream.ok || !upstream.body) {
      return new NextResponse(null, { status: upstream.status === 404 ? 404 : 502 });
    }

    const headers = new Headers();
    const contentType = upstream.headers.get("content-type");
    if (contentType) {
      headers.set("content-type", contentType);
    }
    headers.set("cache-control", "public, max-age=60");
    return new NextResponse(upstream.body, { status: 200, headers });
  } catch {
    return new NextResponse(null, { status: 502 });
  }
}
