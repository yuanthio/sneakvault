"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMemo, useRef, useState } from "react";
import { useForm } from "react-hook-form";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";

import {
  useAdminShippingRatesQuery,
  useCreateShippingRateMutation,
  useDeleteShippingRateMutation,
  useUpdateShippingRateMutation,
} from "../hooks";
import {
  shippingRateSchema,
  type ShippingRateFormValues,
  type ShippingRateValues,
} from "../schemas";
import { canDeleteShippingRate, sortShippingRates } from "../shipping-rates";
import type { ShippingRate } from "../types";

const emptyForm: ShippingRateFormValues = {
  city: "",
  fee: "",
  is_default: false,
};

export function ShippingRatesAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const ratesQuery = useAdminShippingRatesQuery(Boolean(accessToken) && user?.role === "admin");
  const createMutation = useCreateShippingRateMutation();
  const updateMutation = useUpdateShippingRateMutation();
  const deleteMutation = useDeleteShippingRateMutation();
  const [editingId, setEditingId] = useState<string | null>(null);
  const [pendingDeleteId, setPendingDeleteId] = useState<string | null>(null);
  const formRef = useRef<HTMLFormElement>(null);
  const form = useForm<ShippingRateFormValues, unknown, ShippingRateValues>({
    resolver: zodResolver(shippingRateSchema),
    defaultValues: emptyForm,
  });
  const rates = useMemo(
    () => sortShippingRates(ratesQuery.data ?? []),
    [ratesQuery.data],
  );
  const editingRate = rates.find((rate) => rate.id === editingId);
  const pendingDeleteRate = rates.find((rate) => rate.id === pendingDeleteId);

  const resetForm = () => {
    setEditingId(null);
    form.reset(emptyForm);
  };

  const startEdit = (rate: ShippingRate) => {
    setPendingDeleteId(null);
    setEditingId(rate.id);
    form.reset({
      city: rate.city,
      fee: String(rate.fee),
      is_default: rate.is_default,
    });
    requestAnimationFrame(() => {
      formRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      form.setFocus("city");
    });
  };

  const busy =
    createMutation.isPending || updateMutation.isPending || deleteMutation.isPending;

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Shipping rates
        </h1>
        <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
          Store fees are charged by destination city. Cities without their own rate use the default
          fee. Checkout always recalculates shipping on the server.
        </p>
      </FadeIn>

      <form
        ref={formRef}
        className="grid max-w-xl gap-4 border border-border bg-white p-6"
        onSubmit={form.handleSubmit((values) => {
          const payload = {
            city: values.city,
            fee: values.fee,
            is_default: editingRate?.is_default ? true : values.is_default,
          };
          if (editingId) {
            updateMutation.mutate({ id: editingId, payload }, { onSuccess: resetForm });
            return;
          }
          createMutation.mutate(payload, { onSuccess: resetForm });
        })}
      >
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">
          {editingRate ? `Edit ${editingRate.city}` : "Add city rate"}
        </h2>
        {editingRate?.is_default ? (
          <p className="text-sm text-muted-foreground">
            The default rate cannot be deleted or unset here. Set another rate as default first.
          </p>
        ) : (
          <p className="text-sm text-muted-foreground">
            Leave fee at 0 for free shipping. An empty fee is not saved as zero.
          </p>
        )}
        <div className="space-y-2">
          <Label htmlFor="shipping-city">City</Label>
          <Input id="shipping-city" autoComplete="off" {...form.register("city")} />
          {form.formState.errors.city ? (
            <p className="text-sm text-destructive">{form.formState.errors.city.message}</p>
          ) : null}
        </div>
        <div className="space-y-2">
          <Label htmlFor="shipping-fee">Fee (IDR)</Label>
          <Input
            id="shipping-fee"
            inputMode="numeric"
            autoComplete="off"
            {...form.register("fee")}
          />
          {form.formState.errors.fee ? (
            <p className="text-sm text-destructive">{form.formState.errors.fee.message}</p>
          ) : null}
        </div>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            className="size-4"
            disabled={Boolean(editingRate?.is_default)}
            {...form.register("is_default")}
          />
          Use as default rate
        </label>
        {createMutation.isError || updateMutation.isError ? (
          <p className="text-sm text-destructive" role="alert">
            {getErrorMessage(createMutation.error ?? updateMutation.error)}
          </p>
        ) : null}
        <div className="flex gap-2">
          <Button type="submit" disabled={busy}>
            {editingId ? "Save rate" : "Add rate"}
          </Button>
          {editingId ? (
            <Button type="button" variant="outline" onClick={resetForm}>
              Cancel
            </Button>
          ) : null}
        </div>
      </form>

      {ratesQuery.isLoading ? <p className="text-sm text-muted-foreground">Loading rates…</p> : null}
      {ratesQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(ratesQuery.error, "Unable to load shipping rates")}
        </p>
      ) : null}
      {deleteMutation.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(deleteMutation.error, "Unable to delete shipping rate")}
        </p>
      ) : null}

      <div className="space-y-3">
        {rates.map((rate) => (
          <div
            key={rate.id}
            className={`flex flex-wrap items-center justify-between gap-3 border bg-white p-4 ${
              editingId === rate.id ? "border-foreground" : "border-border"
            }`}
          >
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <p className="font-medium">{rate.city}</p>
                {rate.is_default ? <Badge variant="secondary">Default</Badge> : null}
              </div>
              <p className="text-sm text-muted-foreground tabular-nums">{formatIDR(rate.fee)}</p>
            </div>
            <div className="flex gap-2">
              <Button
                type="button"
                variant={editingId === rate.id ? "default" : "outline"}
                onClick={() => startEdit(rate)}
              >
                {editingId === rate.id ? "Editing" : "Edit"}
              </Button>
              {canDeleteShippingRate(rate) ? (
                <Button
                  type="button"
                  variant="outline"
                  disabled={busy}
                  onClick={() => setPendingDeleteId(rate.id)}
                >
                  Delete
                </Button>
              ) : null}
            </div>
            {pendingDeleteRate?.id === rate.id ? (
              <div
                className="w-full space-y-3 border-t border-border pt-3"
                role="alertdialog"
                aria-labelledby={`delete-rate-${rate.id}`}
              >
                <p id={`delete-rate-${rate.id}`} className="text-sm font-medium">
                  Delete the {rate.city} rate?
                </p>
                <p className="text-sm text-muted-foreground">
                  Checkouts to this city will use the default shipping fee after deletion.
                </p>
                <div className="flex flex-wrap gap-2">
                  <Button
                    type="button"
                    variant="destructive"
                    disabled={busy}
                    onClick={() =>
                      deleteMutation.mutate(rate.id, {
                        onSuccess: () => {
                          setPendingDeleteId(null);
                          if (editingId === rate.id) {
                            resetForm();
                          }
                        },
                      })
                    }
                  >
                    {deleteMutation.isPending ? "Deleting…" : "Yes, delete rate"}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    disabled={busy}
                    onClick={() => setPendingDeleteId(null)}
                  >
                    Keep rate
                  </Button>
                </div>
              </div>
            ) : null}
          </div>
        ))}
      </div>
    </div>
  );
}
