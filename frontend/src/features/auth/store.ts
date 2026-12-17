"use client";

import { create } from "zustand";

import {
  clearAuthStorage,
  getAccessToken,
  getRefreshToken,
  getStoredUser,
  setAccessToken,
  setRefreshToken,
  setStoredUser,
  type StoredUser,
} from "@/lib/api";

import { logoutMember } from "./api";
import type { AuthTokens, AuthUser } from "./types";

type AuthState = {
  user: AuthUser | null;
  accessToken: string | null;
  refreshToken: string | null;
  hydrated: boolean;
  hydrate: () => void;
  setSession: (tokens: AuthTokens) => void;
  clearSession: () => void;
  logout: () => Promise<void>;
  isAuthenticated: () => boolean;
};

function toStoredUser(user: AuthUser): StoredUser {
  return {
    id: user.id,
    name: user.name,
    email: user.email,
    role: user.role,
  };
}

export const useAuthStore = create<AuthState>((set, get) => ({
  user: null,
  accessToken: null,
  refreshToken: null,
  hydrated: false,

  hydrate: () => {
    set({
      user: getStoredUser(),
      accessToken: getAccessToken(),
      refreshToken: getRefreshToken(),
      hydrated: true,
    });
  },

  setSession: (tokens) => {
    setAccessToken(tokens.access_token);
    setRefreshToken(tokens.refresh_token);
    setStoredUser(toStoredUser(tokens.user));
    set({
      user: tokens.user,
      accessToken: tokens.access_token,
      refreshToken: tokens.refresh_token,
      hydrated: true,
    });
  },

  clearSession: () => {
    clearAuthStorage();
    set({
      user: null,
      accessToken: null,
      refreshToken: null,
      hydrated: true,
    });
  },

  logout: async () => {
    const { accessToken, refreshToken, clearSession } = get();
    if (accessToken) {
      try {
        await logoutMember(refreshToken);
      } catch {
        // Always clear local session even if the network call fails.
      }
    }
    clearSession();
  },

  isAuthenticated: () => Boolean(get().accessToken && get().user),
}));
