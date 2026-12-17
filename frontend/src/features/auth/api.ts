import { api } from "@/lib/api";

import type { Address, ApiSuccess, AuthTokens } from "./types";

export async function registerMember(payload: {
  name: string;
  email: string;
  password: string;
}): Promise<AuthTokens> {
  const { data } = await api.post<ApiSuccess<AuthTokens>>("/auth/register", payload);
  return data.data;
}

export async function loginMember(payload: {
  email: string;
  password: string;
}): Promise<AuthTokens> {
  const { data } = await api.post<ApiSuccess<AuthTokens>>("/auth/login", payload);
  return data.data;
}

export async function logoutMember(refreshToken?: string | null): Promise<void> {
  await api.post("/auth/logout", refreshToken ? { refresh_token: refreshToken } : {});
}

export async function listAddresses(): Promise<Address[]> {
  const { data } = await api.get<ApiSuccess<Address[]>>("/addresses");
  return data.data;
}

export async function createAddress(payload: {
  recipient_name: string;
  phone: string;
  street_address: string;
  city: string;
  postal_code: string;
  is_default?: boolean;
}): Promise<Address> {
  const { data } = await api.post<ApiSuccess<Address>>("/addresses", payload);
  return data.data;
}
