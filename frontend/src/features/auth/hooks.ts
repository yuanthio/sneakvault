"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { createAddress, listAddresses, loginMember, registerMember } from "./api";
import type { AddressValues, LoginValues, RegisterValues } from "./schemas";
import { useAuthStore } from "./store";

export const addressKeys = {
  all: ["addresses"] as const,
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
