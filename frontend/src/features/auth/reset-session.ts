const RESET_TOKEN_KEY = "sneakvault.reset_token";
const RESET_COMPLETE_KEY = "sneakvault.password_reset_complete";

function canUseSessionStorage(): boolean {
  return typeof window !== "undefined" && typeof window.sessionStorage !== "undefined";
}

export function readResetTokenFromSearch(search: string): string {
  const params = new URLSearchParams(search.startsWith("?") ? search.slice(1) : search);
  return params.get("token")?.trim() ?? "";
}

export function persistResetToken(token: string): void {
  if (!canUseSessionStorage() || !token) {
    return;
  }
  window.sessionStorage.setItem(RESET_TOKEN_KEY, token);
}

export function readPersistedResetToken(): string {
  if (!canUseSessionStorage()) {
    return "";
  }
  return window.sessionStorage.getItem(RESET_TOKEN_KEY)?.trim() ?? "";
}

export function clearPersistedResetToken(): void {
  if (!canUseSessionStorage()) {
    return;
  }
  window.sessionStorage.removeItem(RESET_TOKEN_KEY);
}

export function stripResetTokenFromUrl(): void {
  if (typeof window === "undefined") {
    return;
  }
  const url = new URL(window.location.href);
  if (!url.searchParams.has("token")) {
    return;
  }
  url.searchParams.delete("token");
  const next = `${url.pathname}${url.search}${url.hash}`;
  window.history.replaceState(window.history.state, "", next);
}

export function resolveResetToken(search: string): string {
  const fromUrl = readResetTokenFromSearch(search);
  if (fromUrl) {
    persistResetToken(fromUrl);
    return fromUrl;
  }
  return readPersistedResetToken();
}

export function markPasswordResetComplete(): void {
  if (!canUseSessionStorage()) {
    return;
  }
  window.sessionStorage.setItem(RESET_COMPLETE_KEY, "1");
}

export function peekPasswordResetComplete(): boolean {
  if (!canUseSessionStorage()) {
    return false;
  }
  return window.sessionStorage.getItem(RESET_COMPLETE_KEY) === "1";
}

export function clearPasswordResetComplete(): void {
  if (!canUseSessionStorage()) {
    return;
  }
  window.sessionStorage.removeItem(RESET_COMPLETE_KEY);
}
