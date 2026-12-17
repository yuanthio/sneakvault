"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { getErrorMessage } from "@/lib/errors";

import { useCreateAddressMutation } from "../hooks";
import { addressSchema, type AddressValues } from "../schemas";

type AddressFormProps = {
  onCreated?: () => void;
};

export function AddressForm({ onCreated }: AddressFormProps) {
  const createMutation = useCreateAddressMutation();
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<AddressValues>({
    resolver: zodResolver(addressSchema),
    defaultValues: {
      recipient_name: "",
      phone: "",
      street_address: "",
      city: "",
      postal_code: "",
      is_default: true,
    },
  });

  const onSubmit = handleSubmit(async (values) => {
    try {
      await createMutation.mutateAsync(values);
      reset({
        recipient_name: "",
        phone: "",
        street_address: "",
        city: "",
        postal_code: "",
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
          <Label htmlFor="recipient_name">Recipient name</Label>
          <Input id="recipient_name" aria-invalid={Boolean(errors.recipient_name)} {...register("recipient_name")} />
          {errors.recipient_name ? (
            <p className="text-xs text-destructive">{errors.recipient_name.message}</p>
          ) : null}
        </div>

        <div className="space-y-2">
          <Label htmlFor="phone">Phone</Label>
          <Input id="phone" aria-invalid={Boolean(errors.phone)} {...register("phone")} />
          {errors.phone ? <p className="text-xs text-destructive">{errors.phone.message}</p> : null}
        </div>

        <div className="space-y-2">
          <Label htmlFor="postal_code">Postal code</Label>
          <Input id="postal_code" aria-invalid={Boolean(errors.postal_code)} {...register("postal_code")} />
          {errors.postal_code ? (
            <p className="text-xs text-destructive">{errors.postal_code.message}</p>
          ) : null}
        </div>

        <div className="space-y-2 sm:col-span-2">
          <Label htmlFor="street_address">Street address</Label>
          <Input
            id="street_address"
            aria-invalid={Boolean(errors.street_address)}
            {...register("street_address")}
          />
          {errors.street_address ? (
            <p className="text-xs text-destructive">{errors.street_address.message}</p>
          ) : null}
        </div>

        <div className="space-y-2 sm:col-span-2">
          <Label htmlFor="city">City</Label>
          <Input id="city" aria-invalid={Boolean(errors.city)} {...register("city")} />
          {errors.city ? <p className="text-xs text-destructive">{errors.city.message}</p> : null}
        </div>
      </div>

      <label className="flex items-center gap-2 text-sm text-foreground">
        <input type="checkbox" className="size-4 rounded border-input" {...register("is_default")} />
        Set as primary shipping address
      </label>

      {createMutation.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(createMutation.error, "Unable to save address")}
        </p>
      ) : null}

      <Button type="submit" disabled={createMutation.isPending}>
        {createMutation.isPending ? "Saving…" : "Save address"}
      </Button>
    </form>
  );
}
