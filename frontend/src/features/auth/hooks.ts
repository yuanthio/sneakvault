"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import {
  changePassword,
  createAddress,
  deleteAddress,
  forgotPassword,
  getProfile,
  listAddresses,
  loginMember,
  registerMember,
  resetPassword,
  setDefaultAddress,
  updateAddress,
  updateProfile,
} from "./api";
import type {
  AddressValues,
  ChangePasswordValues,
  ForgotPasswordValues,
  LoginValues,
  ProfileValues,
  RegisterValues,
  ResetPasswordValues,
} from "./schemas";
import { useAuthStore } from "./store";

export const addressKeys = {
  all: ["addresses"] as const,
};

export const profileKeys = {
  me: ["profile"] as const,
};

export function useLoginMutation() {
  const setSession = useAuthStore((state) => state.setSession);
  return useMutation({
    mutationFn: (values: LoginValues) =>
      loginMember({ email: values.email, password: values.password }),
    onSuccess: (tokens) => setSession(tokens),
  });
}

export function useRegisterMutation() {
  const setSession = useAuthStore((state) => state.setSession);
  return useMutation({
    mutationFn: (values: RegisterValues) =>
      registerMember({
        name: values.name,
        email: values.email,
        password: values.password,
      }),
    onSuccess: (tokens) => setSession(tokens),
  });
}

export function useAddressesQuery(enabled: boolean) {
  return useQuery({
    queryKey: addressKeys.all,
    queryFn: listAddresses,
    enabled,
  });
}

export function useCreateAddressMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (values: AddressValues) =>
      createAddress({
        recipient_name: values.recipient_name,
        phone: values.phone,
        street_address: values.street_address,
        city: values.city,
        postal_code: values.postal_code,
        is_default: values.is_default,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: addressKeys.all });
    },
  });
}

export function useUpdateAddressMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ addressId, values }: { addressId: string; values: AddressValues }) =>
      updateAddress(addressId, {
        recipient_name: values.recipient_name,
        phone: values.phone,
        street_address: values.street_address,
        city: values.city,
        postal_code: values.postal_code,
        is_default: values.is_default,
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: addressKeys.all });
    },
  });
}

export function useDeleteAddressMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (addressId: string) => deleteAddress(addressId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: addressKeys.all });
    },
  });
}

export function useSetDefaultAddressMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (addressId: string) => setDefaultAddress(addressId),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: addressKeys.all });
    },
  });
}

export function useProfileQuery(enabled: boolean) {
  return useQuery({
    queryKey: profileKeys.me,
    queryFn: getProfile,
    enabled,
  });
}

export function useUpdateProfileMutation() {
  const queryClient = useQueryClient();
  const setSession = useAuthStore((state) => state.setSession);

  return useMutation({
    mutationFn: (values: ProfileValues) => updateProfile({ name: values.name }),
    onSuccess: (user) => {
      void queryClient.invalidateQueries({ queryKey: profileKeys.me });
      // Read tokens at success time so a 401 refresh during PUT /me is not overwritten.
      const { accessToken, refreshToken } = useAuthStore.getState();
      if (accessToken && refreshToken) {
        setSession({
          access_token: accessToken,
          refresh_token: refreshToken,
          token_type: "Bearer",
          expires_in: 0,
          user,
        });
      }
    },
  });
}

export function useChangePasswordMutation() {
  return useMutation({
    mutationFn: (values: ChangePasswordValues) =>
      changePassword({
        current_password: values.current_password,
        new_password: values.new_password,
      }),
  });
}

export function useForgotPasswordMutation() {
  return useMutation({
    mutationFn: (values: ForgotPasswordValues) => forgotPassword({ email: values.email }),
  });
}

export function useResetPasswordMutation() {
  const clearSession = useAuthStore((state) => state.clearSession);
  return useMutation({
    mutationFn: ({ token, values }: { token: string; values: ResetPasswordValues }) =>
      resetPassword({ token, new_password: values.password }),
    onSuccess: () => {
      // Reset revokes existing refresh/access tokens, so drop any leftover local session.
      clearSession();
    },
  });
}
