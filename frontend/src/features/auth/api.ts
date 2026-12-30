import { api } from "@/lib/api";

import type { Address, ApiSuccess, AuthTokens, AuthUser } from "./types";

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

export async function getProfile(): Promise<AuthUser> {
  const { data } = await api.get<ApiSuccess<AuthUser>>("/me");
  return data.data;
}

export async function updateProfile(payload: { name: string }): Promise<AuthUser> {
  const { data } = await api.put<ApiSuccess<AuthUser>>("/me", payload);
  return data.data;
}

export async function changePassword(payload: {
  current_password: string;
  new_password: string;
}): Promise<void> {
  await api.put("/me/password", payload);
}

export async function forgotPassword(payload: { email: string }): Promise<string> {
  const { data } = await api.post<ApiSuccess<{ message: string }>>("/auth/forgot-password", payload);
  return data.data.message;
}

export async function resetPassword(payload: {
  token: string;
  new_password: string;
}): Promise<void> {
  await api.post("/auth/reset-password", payload);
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

export async function updateAddress(
  addressId: string,
  payload: {
    recipient_name: string;
    phone: string;
    street_address: string;
    city: string;
    postal_code: string;
    is_default?: boolean;
  },
): Promise<Address> {
  const { data } = await api.put<ApiSuccess<Address>>(
    `/addresses/${encodeURIComponent(addressId)}`,
    payload,
  );
  return data.data;
}

export async function deleteAddress(addressId: string): Promise<void> {
  await api.delete(`/addresses/${encodeURIComponent(addressId)}`);
}

export async function setDefaultAddress(addressId: string): Promise<Address> {
  const { data } = await api.put<ApiSuccess<Address>>(
    `/addresses/${encodeURIComponent(addressId)}/default`,
  );
  return data.data;
}
