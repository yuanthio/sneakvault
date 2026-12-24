import axios, { type InternalAxiosRequestConfig } from "axios";

const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080/api/v1";

export const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15000,
  headers: {
    "Content-Type": "application/json",
  },
});

const ACCESS_TOKEN_KEY = "sneakvault.access_token";
const REFRESH_TOKEN_KEY = "sneakvault.refresh_token";
const USER_KEY = "sneakvault.user";

export const AUTH_REFRESHED_EVENT = "sneakvault:session-refreshed";
export const AUTH_CLEARED_EVENT = "sneakvault:session-cleared";

export type StoredUser = {
  id: string;
  name: string;
  email: string;
  role: string;
};

type RetriableConfig = InternalAxiosRequestConfig & { _retry?: boolean };

type RefreshSuccess = {
  success: true;
  data: {
    access_token: string;
    refresh_token: string;
    user: StoredUser;
  };
};

let refreshInFlight: Promise<string> | null = null;

export function getAccessToken(): string | null {
  if (typeof window === "undefined") {
    return null;
  }
  return window.localStorage.getItem(ACCESS_TOKEN_KEY);
}

export function getRefreshToken(): string | null {
  if (typeof window === "undefined") {
    return null;
  }
  return window.localStorage.getItem(REFRESH_TOKEN_KEY);
}

export function getStoredUser(): StoredUser | null {
  if (typeof window === "undefined") {
    return null;
  }
  const raw = window.localStorage.getItem(USER_KEY);
  if (!raw) {
    return null;
  }
  try {
    return JSON.parse(raw) as StoredUser;
  } catch {
    return null;
  }
}

export function setAccessToken(token: string | null): void {
  if (typeof window === "undefined") {
    return;
  }
  if (!token) {
    window.localStorage.removeItem(ACCESS_TOKEN_KEY);
    return;
  }
  window.localStorage.setItem(ACCESS_TOKEN_KEY, token);
}

export function setRefreshToken(token: string | null): void {
  if (typeof window === "undefined") {
    return;
  }
  if (!token) {
    window.localStorage.removeItem(REFRESH_TOKEN_KEY);
    return;
  }
  window.localStorage.setItem(REFRESH_TOKEN_KEY, token);
}

export function setStoredUser(user: StoredUser | null): void {
  if (typeof window === "undefined") {
    return;
  }
  if (!user) {
    window.localStorage.removeItem(USER_KEY);
    return;
  }
  window.localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearAuthStorage(): void {
  setAccessToken(null);
  setRefreshToken(null);
  setStoredUser(null);
}

function notifySession(eventName: string): void {
  if (typeof window === "undefined") {
    return;
  }
  window.dispatchEvent(new Event(eventName));
}

function requestPath(config?: InternalAxiosRequestConfig): string {
  return config?.url ?? "";
}

function isPublicAuthRequest(url: string): boolean {
  return (
    url.includes("/auth/login") ||
    url.includes("/auth/register") ||
    url.includes("/auth/refresh") ||
    url.includes("/auth/forgot-password") ||
    url.includes("/auth/reset-password")
  );
}

function apiErrorMessage(error: unknown): string {
  if (!axios.isAxiosError(error)) {
    return "";
  }
  const data = error.response?.data as { error?: { message?: string } } | undefined;
  return data?.error?.message ?? "";
}

function isCredentialFailure(error: unknown): boolean {
  const message = apiErrorMessage(error);
  return message === "current password is incorrect" || message === "invalid email or password";
}

async function rotateRefreshToken(): Promise<string> {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    throw new Error("missing refresh token");
  }

  // Bare axios avoids the 401 interceptor looping on the refresh call itself.
  const { data } = await axios.post<RefreshSuccess>(
    `${API_BASE_URL}/auth/refresh`,
    { refresh_token: refreshToken },
    { timeout: 15000, headers: { "Content-Type": "application/json" } },
  );

  setAccessToken(data.data.access_token);
  setRefreshToken(data.data.refresh_token);
  setStoredUser(data.data.user);
  notifySession(AUTH_REFRESHED_EVENT);
  return data.data.access_token;
}

function refreshAccessToken(): Promise<string> {
  if (!refreshInFlight) {
    refreshInFlight = rotateRefreshToken().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

function endSession(): void {
  clearAuthStorage();
  notifySession(AUTH_CLEARED_EVENT);
}

api.interceptors.request.use((config) => {
  const token = getAccessToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (!axios.isAxiosError(error) || error.response?.status !== 401) {
      return Promise.reject(error);
    }

    const original = error.config as RetriableConfig | undefined;
    const url = requestPath(original);

    if (!original || isPublicAuthRequest(url) || isCredentialFailure(error)) {
      return Promise.reject(error);
    }

    if (original._retry || !getRefreshToken()) {
      endSession();
      return Promise.reject(error);
    }

    original._retry = true;
    try {
      const accessToken = await refreshAccessToken();
      original.headers.Authorization = `Bearer ${accessToken}`;
      return api(original);
    } catch {
      endSession();
      return Promise.reject(error);
    }
  },
);
