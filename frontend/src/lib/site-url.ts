const DEFAULT_SITE_URL = "http://localhost:3000";

// Canonical and Open Graph URLs use this configured origin, never the request Host.
export function siteOrigin(raw: string | undefined = process.env.NEXT_PUBLIC_SITE_URL): string {
  const candidate = raw?.trim() || DEFAULT_SITE_URL;
  try {
    const url = new URL(candidate);
    if (url.protocol !== "http:" && url.protocol !== "https:") {
      return DEFAULT_SITE_URL;
    }
    if (url.username || url.password) {
      return DEFAULT_SITE_URL;
    }
    return url.origin;
  } catch {
    return DEFAULT_SITE_URL;
  }
}

export function absoluteSiteUrl(path: string, origin: string = siteOrigin()): string {
  if (!path.startsWith("/") || path.startsWith("//") || path.includes("\\") || path.includes("?") || path.includes("#")) {
    return origin;
  }
  return new URL(path, `${origin}/`).toString();
}
