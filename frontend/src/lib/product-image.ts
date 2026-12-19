const LOCAL_OBJECT_HOSTS = new Set(["localhost:9000", "127.0.0.1:9000", "silo:9000"]);

// Next.js image optimization runs inside the frontend container, which cannot fetch
// browser-facing localhost:9000. Rewrite Compose object URLs onto a local proxy path.
export function resolveProductImageSrc(url: string): string {
  if (!url) {
    return url;
  }

  try {
    const parsed = new URL(url);
    if (LOCAL_OBJECT_HOSTS.has(parsed.host)) {
      return `/silo-assets${parsed.pathname}${parsed.search}`;
    }
  } catch {
    return url;
  }

  return url;
}
