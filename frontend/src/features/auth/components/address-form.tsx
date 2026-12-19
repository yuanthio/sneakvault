"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect } from "react";
import { useForm } from "react-hook-form";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { getErrorMessage } from "@/lib/errors";

import { useCreateAddressMutation, useUpdateAddressMutation } from "../hooks";
import { addressSchema, type AddressValues } from "../schemas";
import type { Address } from "../types";

type AddressFormProps = {
  address?: Address | null;
  onCreated?: () => void;
  onSaved?: () => void;
  onCancel?: () => void;
};

const emptyValues: AddressValues = {
  recipient_name: "",
  phone: "",
  street_address: "",
  city: "",
  postal_code: "",
  is_default: true,
};

function valuesFromAddress(address: Address): AddressValues {
  return {
    recipient_name: address.recipient_name,
    phone: address.phone,
    street_address: address.street_address,
    city: address.city,
    postal_code: address.postal_code,
    is_default: address.is_default,
  };
}

export function AddressForm({ address = null, onCreated, onSaved, onCancel }: AddressFormProps) {
  const isEdit = Boolean(address);
  const fieldPrefix = isEdit ? "edit-address" : "address";
  const createMutation = useCreateAddressMutation();
  const updateMutation = useUpdateAddressMutation();
  const pending = createMutation.isPending || updateMutation.isPending;
  const mutationError = isEdit ? updateMutation.error : createMutation.error;
  const mutationFailed = isEdit ? updateMutation.isError : createMutation.isError;

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<AddressValues>({
    resolver: zodResolver(addressSchema),
    defaultValues: address ? valuesFromAddress(address) : emptyValues,
  });

  useEffect(() => {
    reset(address ? valuesFromAddress(address) : emptyValues);
  }, [address, reset]);

  const onSubmit = handleSubmit(async (values) => {
    try {
      if (address) {
        await updateMutation.mutateAsync({ addressId: address.id, values });
        onSaved?.();
        return;
      }
      await createMutation.mutateAsync(values);
      reset({
        ...emptyValues,
        is_default: false,
      });
      onCreated?.();
    } catch {
      // Error surface via mutation.error
    }
  });

  return (
    <form className="space-y-4" onSubmit={onSubmit} noValidate>
      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-2 sm:col-span-2">
          <Label htmlFor={`${fieldPrefix}-recipient_name`}>Recipient name</Label>
          <Input
            id={`${fieldPrefix}-recipient_name`}
            aria-invalid={Boolean(errors.recipient_name)}
            {...register("recipient_name")}
          />
          {errors.recipient_name ? (
            <p className="text-xs text-destructive">{errors.recipient_name.message}</p>
          ) : null}
        </div>

        <div className="space-y-2">
          <Label htmlFor={`${fieldPrefix}-phone`}>Phone</Label>
          <Input id={`${fieldPrefix}-phone`} aria-invalid={Boolean(errors.phone)} {...register("phone")} />
          {errors.phone ? <p className="text-xs text-destructive">{errors.phone.message}</p> : null}
        </div>

        <div className="space-y-2">
          <Label htmlFor={`${fieldPrefix}-postal_code`}>Postal code</Label>
          <Input
            id={`${fieldPrefix}-postal_code`}
            aria-invalid={Boolean(errors.postal_code)}
            {...register("postal_code")}
          />
          {errors.postal_code ? (
            <p className="text-xs text-destructive">{errors.postal_code.message}</p>
          ) : null}
        </div>

        <div className="space-y-2 sm:col-span-2">
          <Label htmlFor={`${fieldPrefix}-street_address`}>Street address</Label>
          <Input
            id={`${fieldPrefix}-street_address`}
            aria-invalid={Boolean(errors.street_address)}
            {...register("street_address")}
          />
          {errors.street_address ? (
            <p className="text-xs text-destructive">{errors.street_address.message}</p>
          ) : null}
        </div>

        <div className="space-y-2 sm:col-span-2">
          <Label htmlFor={`${fieldPrefix}-city`}>City</Label>
          <Input id={`${fieldPrefix}-city`} aria-invalid={Boolean(errors.city)} {...register("city")} />
          {errors.city ? <p className="text-xs text-destructive">{errors.city.message}</p> : null}
        </div>
      </div>

      <label className="flex items-center gap-2 text-sm text-foreground">
        <input type="checkbox" className="size-4 rounded border-input" {...register("is_default")} />
        Set as primary shipping address
      </label>

      {mutationFailed ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(mutationError, "Unable to save address")}
        </p>
      ) : null}

      <div className="flex flex-wrap gap-2">
        <Button type="submit" disabled={pending}>
          {pending ? "Saving…" : isEdit ? "Update address" : "Save address"}
        </Button>
        {isEdit && onCancel ? (
          <Button type="button" variant="outline" onClick={onCancel} disabled={pending}>
            Cancel
          </Button>
        ) : null}
      </div>
    </form>
  );
}
