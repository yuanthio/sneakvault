export function safeInternalPath(path: string | null | undefined): string | null {
  if (!path) {
    return null;
  }

  const trimmed = path.trim();
  if (!trimmed.startsWith("/")) {
    return null;
  }
  // Protocol-relative URLs such as //evil.example must not be treated as in-app paths.
  if (trimmed.startsWith("//") || trimmed.includes("\\") || trimmed.includes("://")) {
    return null;
  }
  if (/[\u0000-\u001F\u007F]/.test(trimmed)) {
    return null;
  }
  return trimmed;
}
