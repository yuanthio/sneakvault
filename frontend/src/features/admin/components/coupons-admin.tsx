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

import { deactivateCouponConfirm } from "../confirm";
import {
  couponToFormValues,
  couponToUpsertPayload,
  emptyCouponForm,
  formatCouponOffer,
  sortCoupons,
  toUpsertCouponPayload,
} from "../coupons";
import {
  useAdminCouponsQuery,
  useCreateCouponMutation,
  useUpdateCouponMutation,
} from "../hooks";
import { couponSchema, type CouponFormValues } from "../schemas";
import type { Coupon, UpsertCouponPayload } from "../types";
import { AdminListSkeleton } from "./admin-list-skeleton";
import { ConfirmActionDialog } from "./confirm-action-dialog";

export function CouponsAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const couponsQuery = useAdminCouponsQuery(Boolean(accessToken) && user?.role === "admin");
  const createMutation = useCreateCouponMutation();
  const updateMutation = useUpdateCouponMutation();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [pendingDeactivate, setPendingDeactivate] = useState<Coupon | null>(null);
  const [pendingSaveDeactivate, setPendingSaveDeactivate] = useState<{
    payload: UpsertCouponPayload;
    code: string;
  } | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const form = useForm<CouponFormValues>({
    resolver: zodResolver(couponSchema),
    defaultValues: emptyCouponForm,
  });
  const coupons = useMemo(() => sortCoupons(couponsQuery.data ?? []), [couponsQuery.data]);
  const editingCoupon = coupons.find((coupon) => coupon.id === editingId);
  const busy = createMutation.isPending || updateMutation.isPending;

  const closeDialog = () => {
    setDialogOpen(false);
    setEditingId(null);
    setFormError(null);
    setPendingSaveDeactivate(null);
    form.reset(emptyCouponForm);
    createMutation.reset();
    updateMutation.reset();
  };

  const startCreate = () => {
    setEditingId(null);
    setFormError(null);
    form.reset(emptyCouponForm);
    setDialogOpen(true);
  };

  const startEdit = (coupon: Coupon) => {
    setFormError(null);
    setEditingId(coupon.id);
    form.reset(couponToFormValues(coupon));
    setDialogOpen(true);
  };

  const saveCoupon = (payload: UpsertCouponPayload) => {
    if (editingId) {
      updateMutation.mutate(
        { id: editingId, payload },
        {
          onSuccess: () => {
            toast.success(payload.is_active ? "Coupon saved" : "Coupon deactivated");
            closeDialog();
          },
          onError: (error) => toast.error(getErrorMessage(error, "Unable to update coupon")),
        },
      );
      return;
    }
    createMutation.mutate(payload, {
      onSuccess: () => {
        toast.success("Coupon created");
        closeDialog();
      },
      onError: (error) => toast.error(getErrorMessage(error, "Unable to create coupon")),
    });
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <h1 className="font-[family-name:var(--font-display)] text-4xl font-bold tracking-tight">
              Coupons
            </h1>
            <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
              Discounts apply to the product subtotal only. Checkout always recalculates the coupon on
              the server. Deactivate a code to stop new redemptions without deleting history.
            </p>
          </div>
          <Button type="button" onClick={startCreate}>
            Create coupon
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
          if (busy) {
            return;
          }
          closeDialog();
        }}
      >
        <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl" showCloseButton={!busy}>
          <DialogHeader>
            <DialogTitle>{editingCoupon ? `Edit ${editingCoupon.code}` : "Create coupon"}</DialogTitle>
            <DialogDescription>
              Leave maximum discount or usage limit empty for no cap. Times use your local timezone.
            </DialogDescription>
          </DialogHeader>
          <form
            className="grid gap-4"
            onSubmit={form.handleSubmit((values) => {
              setFormError(null);
              try {
                const payload = toUpsertCouponPayload(values, editingCoupon);
                if (editingCoupon?.is_active && !payload.is_active) {
                  setPendingSaveDeactivate({ payload, code: editingCoupon.code });
                  return;
                }
                saveCoupon(payload);
              } catch (error) {
                setFormError(getErrorMessage(error, "Coupon form is invalid"));
              }
            })}
          >
            <div className="space-y-2">
              <Label htmlFor="coupon-code">Code</Label>
              <Input id="coupon-code" autoComplete="off" spellCheck={false} {...form.register("code")} />
              {form.formState.errors.code ? (
                <p className="text-sm text-destructive">{form.formState.errors.code.message}</p>
              ) : null}
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="coupon-type">Discount type</Label>
                <select
                  id="coupon-type"
                  className="h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm"
                  {...form.register("discount_type")}
                >
                  <option value="PERCENT">Percent</option>
                  <option value="FIXED">Fixed amount</option>
                </select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="coupon-value">Discount value</Label>
                <Input
                  id="coupon-value"
                  inputMode="numeric"
                  autoComplete="off"
                  {...form.register("discount_value")}
                />
                {form.formState.errors.discount_value ? (
                  <p className="text-sm text-destructive">{form.formState.errors.discount_value.message}</p>
                ) : null}
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="coupon-min">Minimum subtotal (IDR)</Label>
                <Input id="coupon-min" inputMode="numeric" autoComplete="off" {...form.register("min_subtotal")} />
                {form.formState.errors.min_subtotal ? (
                  <p className="text-sm text-destructive">{form.formState.errors.min_subtotal.message}</p>
                ) : null}
              </div>
              <div className="space-y-2">
                <Label htmlFor="coupon-max">Maximum discount (IDR)</Label>
                <Input
                  id="coupon-max"
                  inputMode="numeric"
                  autoComplete="off"
                  placeholder="No cap"
                  {...form.register("max_discount")}
                />
                {form.formState.errors.max_discount ? (
                  <p className="text-sm text-destructive">{form.formState.errors.max_discount.message}</p>
                ) : null}
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="coupon-usage">Usage limit</Label>
                <Input
                  id="coupon-usage"
                  inputMode="numeric"
                  autoComplete="off"
                  placeholder="Unlimited"
                  {...form.register("usage_limit")}
                />
                {form.formState.errors.usage_limit ? (
                  <p className="text-sm text-destructive">{form.formState.errors.usage_limit.message}</p>
                ) : null}
              </div>
              <div className="space-y-2">
                <Label htmlFor="coupon-per-user">Per-member limit</Label>
                <Input
                  id="coupon-per-user"
                  inputMode="numeric"
                  autoComplete="off"
                  {...form.register("per_user_limit")}
                />
                {form.formState.errors.per_user_limit ? (
                  <p className="text-sm text-destructive">{form.formState.errors.per_user_limit.message}</p>
                ) : null}
              </div>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-2">
                <Label htmlFor="coupon-start">Starts at</Label>
                <Input id="coupon-start" type="datetime-local" step={1} {...form.register("starts_at")} />
                {form.formState.errors.starts_at ? (
                  <p className="text-sm text-destructive">{form.formState.errors.starts_at.message}</p>
                ) : null}
              </div>
              <div className="space-y-2">
                <Label htmlFor="coupon-end">Ends at</Label>
                <Input id="coupon-end" type="datetime-local" step={1} {...form.register("ends_at")} />
                {form.formState.errors.ends_at ? (
                  <p className="text-sm text-destructive">{form.formState.errors.ends_at.message}</p>
                ) : null}
              </div>
            </div>
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" className="size-4" {...form.register("is_active")} />
              Active
            </label>
            {formError ? (
              <p className="text-sm text-destructive" role="alert">
                {formError}
              </p>
            ) : null}
            <DialogFooter>
              <Button type="button" variant="outline" disabled={busy} onClick={closeDialog}>
                Cancel
              </Button>
              <Button type="submit" disabled={busy}>
                {editingId ? "Save coupon" : "Create coupon"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {couponsQuery.isLoading ? <AdminListSkeleton /> : null}
      {couponsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(couponsQuery.error, "Unable to load coupons")}
        </p>
      ) : null}

      <div className="space-y-3">
        {coupons.map((coupon) => (
          <div key={coupon.id} className="flex flex-wrap items-center justify-between gap-3 border border-border bg-white p-4">
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <p className="font-medium">{coupon.code}</p>
                <Badge variant={coupon.is_active ? "secondary" : "outline"}>
                  {coupon.is_active ? "Active" : "Inactive"}
                </Badge>
              </div>
              <p className="text-sm text-muted-foreground">
                {formatCouponOffer(coupon)} · min {formatIDR(coupon.min_subtotal)} · {coupon.per_user_limit} per
                member
                {coupon.usage_limit == null ? "" : ` · ${coupon.usage_limit} uses`}
              </p>
              <p className="text-xs text-muted-foreground">
                {new Date(coupon.starts_at).toLocaleString("id-ID")} –{" "}
                {new Date(coupon.ends_at).toLocaleString("id-ID")}
              </p>
            </div>
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => startEdit(coupon)}>
                Edit
              </Button>
              {coupon.is_active ? (
                <Button
                  type="button"
                  variant="outline"
                  disabled={busy}
                  onClick={() => setPendingDeactivate(coupon)}
                >
                  Deactivate
                </Button>
              ) : (
                <Button
                  type="button"
                  variant="outline"
                  disabled={busy}
                  onClick={() =>
                    updateMutation.mutate(
                      { id: coupon.id, payload: couponToUpsertPayload(coupon, true) },
                      {
                        onSuccess: () => toast.success("Coupon activated"),
                        onError: (error) => toast.error(getErrorMessage(error, "Unable to activate coupon")),
                      },
                    )
                  }
                >
                  Activate
                </Button>
              )}
            </div>
          </div>
        ))}
      </div>

      <ConfirmActionDialog
        open={pendingDeactivate !== null}
        copy={pendingDeactivate ? deactivateCouponConfirm(pendingDeactivate.code) : null}
        pending={updateMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingDeactivate(null);
          }
        }}
        onConfirm={() => {
          if (!pendingDeactivate) {
            return;
          }
          updateMutation.mutate(
            {
              id: pendingDeactivate.id,
              payload: couponToUpsertPayload(pendingDeactivate, false),
            },
            {
              onSuccess: () => {
                toast.success("Coupon deactivated");
                setPendingDeactivate(null);
                if (editingId === pendingDeactivate.id) {
                  closeDialog();
                }
              },
              onError: (error) => toast.error(getErrorMessage(error, "Unable to deactivate coupon")),
            },
          );
        }}
      />
      <ConfirmActionDialog
        open={pendingSaveDeactivate !== null}
        copy={pendingSaveDeactivate ? deactivateCouponConfirm(pendingSaveDeactivate.code) : null}
        pending={updateMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setPendingSaveDeactivate(null);
          }
        }}
        onConfirm={() => {
          if (!pendingSaveDeactivate) {
            return;
          }
          saveCoupon(pendingSaveDeactivate.payload);
        }}
      />
    </div>
  );
}
