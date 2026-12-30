"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMemo, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";

import { FadeIn } from "@/components/motion/fade-in";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/features/auth";
import { getErrorMessage } from "@/lib/errors";
import { formatIDR } from "@/lib/format";

import { deleteShippingRateConfirm } from "../confirm";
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
import { AdminListSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";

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
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [pendingDelete, setPendingDelete] = useState<ShippingRate | null>(null);
  const form = useForm<ShippingRateFormValues, unknown, ShippingRateValues>({
    resolver: zodResolver(shippingRateSchema),
    defaultValues: emptyForm,
  });
  const rates = useMemo(() => sortShippingRates(ratesQuery.data ?? []), [ratesQuery.data]);
  const editingRate = rates.find((rate) => rate.id === editingId);
  const busy = createMutation.isPending || updateMutation.isPending || deleteMutation.isPending;

  const closeDialog = () => {
    setDialogOpen(false);
    setEditingId(null);
    form.reset(emptyForm);
    createMutation.reset();
    updateMutation.reset();
  };

  const startEdit = (rate: ShippingRate) => {
    setEditingId(rate.id);
    form.reset({
      city: rate.city,
      fee: String(rate.fee),
      is_default: rate.is_default,
    });
    setDialogOpen(true);
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
              Shipping rates
            </h1>
            <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
              Store fees are charged by destination city. Cities without their own rate use the default
              fee. Checkout always recalculates shipping on the server.
            </p>
          </div>
          <Button
            type="button"
            onClick={() => {
              setEditingId(null);
              form.reset(emptyForm);
              setDialogOpen(true);
            }}
          >
            Add city rate
          </Button>
        </div>
      </FadeIn>

      <Dialog
        open={dialogOpen}
        onOpenChange={(open) => {
          if (open) {
            setDialogOpen(true);
            return;
          }
          if (createMutation.isPending || updateMutation.isPending) {
            return;
          }
          closeDialog();
        }}
      >
        <DialogContent className="sm:max-w-lg" showCloseButton={!createMutation.isPending && !updateMutation.isPending}>
          <DialogHeader>
            <DialogTitle>{editingRate ? `Edit ${editingRate.city}` : "Add city rate"}</DialogTitle>
            <DialogDescription>
              {editingRate?.is_default
                ? "The default rate cannot be deleted or unset here. Set another rate as default first."
                : "Leave fee at 0 for free shipping. An empty fee is not saved as zero."}
            </DialogDescription>
          </DialogHeader>
          <form
            className="grid gap-4"
            onSubmit={form.handleSubmit((values) => {
              const payload = {
                city: values.city,
                fee: values.fee,
                is_default: editingRate?.is_default ? true : values.is_default,
              };
              if (editingId) {
                updateMutation.mutate(
                  { id: editingId, payload },
                  {
                    onSuccess: () => {
                      toast.success("Shipping rate updated");
                      closeDialog();
                    },
                    onError: (error) => toast.error(getErrorMessage(error, "Unable to update shipping rate")),
                  },
                );
                return;
              }
              createMutation.mutate(payload, {
                onSuccess: () => {
                  toast.success("Shipping rate created");
                  closeDialog();
                },
                onError: (error) => toast.error(getErrorMessage(error, "Unable to create shipping rate")),
              });
            })}
          >
            <div className="space-y-2">
              <Label htmlFor="shipping-city">City</Label>
              <Input id="shipping-city" autoComplete="off" {...form.register("city")} />
              {form.formState.errors.city ? (
                <p className="text-sm text-destructive">{form.formState.errors.city.message}</p>
              ) : null}
            </div>
            <div className="space-y-2">
              <Label htmlFor="shipping-fee">Fee (IDR)</Label>
              <Input id="shipping-fee" inputMode="numeric" autoComplete="off" {...form.register("fee")} />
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
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={createMutation.isPending || updateMutation.isPending}
                onClick={closeDialog}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={busy}>
                {editingId ? "Save rate" : "Add rate"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {ratesQuery.isLoading ? <AdminListSkeleton /> : null}
      {ratesQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(ratesQuery.error, "Unable to load shipping rates")}
        </p>
      ) : null}

      <div className="space-y-3">
        {rates.map((rate) => (
          <div key={rate.id} className="flex flex-wrap items-center justify-between gap-3 border border-border bg-white p-4">
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <p className="font-medium">{rate.city}</p>
                {rate.is_default ? <Badge variant="secondary">Default</Badge> : null}
              </div>
              <p className="text-sm text-muted-foreground tabular-nums">{formatIDR(rate.fee)}</p>
            </div>
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => startEdit(rate)}>
                Edit
              </Button>
              {canDeleteShippingRate(rate) ? (
                <Button type="button" variant="outline" disabled={busy} onClick={() => setPendingDelete(rate)}>
                  Delete
                </Button>
              ) : null}
            </div>
          </div>
        ))}
      </div>

      <ConfirmActionDialog
        open={pendingDelete !== null}
        copy={pendingDelete ? deleteShippingRateConfirm(pendingDelete.city) : null}
        pending={deleteMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingDelete(null);
          }
        }}
        onConfirm={() => {
          if (!pendingDelete) {
            return;
          }
          deleteMutation.mutate(pendingDelete.id, {
            onSuccess: () => {
              toast.success("Shipping rate deleted");
              setPendingDelete(null);
              if (editingId === pendingDelete.id) {
                closeDialog();
              }
            },
            onError: (error) => toast.error(getErrorMessage(error, "Unable to delete shipping rate")),
          });
        }}
      />
    </div>
  );
}
