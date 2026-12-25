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
import type { Coupon } from "../types";

export function CouponsAdmin() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const user = useAuthStore((state) => state.user);
  const couponsQuery = useAdminCouponsQuery(Boolean(accessToken) && user?.role === "admin");
  const createMutation = useCreateCouponMutation();
  const updateMutation = useUpdateCouponMutation();
  const [editingId, setEditingId] = useState<string | null>(null);
  const [pendingToggleId, setPendingToggleId] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const formRef = useRef<HTMLFormElement>(null);
  const form = useForm<CouponFormValues>({
    resolver: zodResolver(couponSchema),
    defaultValues: emptyCouponForm,
  });
  const coupons = useMemo(() => sortCoupons(couponsQuery.data ?? []), [couponsQuery.data]);
  const editingCoupon = coupons.find((coupon) => coupon.id === editingId);
  const pendingToggleCoupon = coupons.find((coupon) => coupon.id === pendingToggleId);
  const busy = createMutation.isPending || updateMutation.isPending;

  const resetForm = () => {
    setEditingId(null);
    setFormError(null);
    form.reset(emptyCouponForm);
  };

  const startEdit = (coupon: Coupon) => {
    setPendingToggleId(null);
    setFormError(null);
    setEditingId(coupon.id);
    form.reset(couponToFormValues(coupon));
    requestAnimationFrame(() => {
      formRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      form.setFocus("code");
    });
  };

  return (
    <div className="mx-auto w-full max-w-6xl space-y-8">
      <FadeIn>
        <h1 className="font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
          Coupons
        </h1>
        <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
          Discounts apply to the product subtotal only. Checkout always recalculates the coupon on
          the server. Deactivate a code to stop new redemptions without deleting history.
        </p>
      </FadeIn>

      <form
        ref={formRef}
        className="grid max-w-xl gap-4 border border-border bg-white p-6"
        onSubmit={form.handleSubmit((values) => {
          setFormError(null);
          try {
            const payload = toUpsertCouponPayload(values, editingCoupon);
            if (editingId) {
              updateMutation.mutate({ id: editingId, payload }, { onSuccess: resetForm });
              return;
            }
            createMutation.mutate(payload, { onSuccess: resetForm });
          } catch (error) {
            setFormError(getErrorMessage(error, "Coupon form is invalid"));
          }
        })}
      >
        <h2 className="font-[family-name:var(--font-display)] text-2xl font-bold">
          {editingCoupon ? `Edit ${editingCoupon.code}` : "Create coupon"}
        </h2>
        <p className="text-sm text-muted-foreground">
          Leave maximum discount or usage limit empty for no cap. Times use your local timezone.
        </p>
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
            <Input
              id="coupon-min"
              inputMode="numeric"
              autoComplete="off"
              {...form.register("min_subtotal")}
            />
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
        {formError || createMutation.isError || updateMutation.isError ? (
          <p className="text-sm text-destructive" role="alert">
            {formError ?? getErrorMessage(createMutation.error ?? updateMutation.error)}
          </p>
        ) : null}
        <div className="flex gap-2">
          <Button type="submit" disabled={busy}>
            {editingId ? "Save coupon" : "Create coupon"}
          </Button>
          {editingId ? (
            <Button type="button" variant="outline" onClick={resetForm}>
              Cancel
            </Button>
          ) : null}
        </div>
      </form>

      {couponsQuery.isLoading ? <p className="text-sm text-muted-foreground">Loading coupons…</p> : null}
      {couponsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(couponsQuery.error, "Unable to load coupons")}
        </p>
      ) : null}

      <div className="space-y-3">
        {coupons.map((coupon) => (
          <div
            key={coupon.id}
            className={`flex flex-wrap items-center justify-between gap-3 border bg-white p-4 ${
              editingId === coupon.id ? "border-foreground" : "border-border"
            }`}
          >
            <div>
              <div className="flex flex-wrap items-center gap-2">
                <p className="font-medium">{coupon.code}</p>
                <Badge variant={coupon.is_active ? "secondary" : "outline"}>
                  {coupon.is_active ? "Active" : "Inactive"}
                </Badge>
              </div>
              <p className="text-sm text-muted-foreground">
                {formatCouponOffer(coupon)} · min {formatIDR(coupon.min_subtotal)} ·{" "}
                {coupon.per_user_limit} per member
                {coupon.usage_limit == null ? "" : ` · ${coupon.usage_limit} uses`}
              </p>
              <p className="text-xs text-muted-foreground">
                {new Date(coupon.starts_at).toLocaleString("id-ID")} –{" "}
                {new Date(coupon.ends_at).toLocaleString("id-ID")}
              </p>
            </div>
            <div className="flex gap-2">
              <Button
                type="button"
                variant={editingId === coupon.id ? "default" : "outline"}
                onClick={() => startEdit(coupon)}
              >
                {editingId === coupon.id ? "Editing" : "Edit"}
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={busy}
                onClick={() => setPendingToggleId(coupon.id)}
              >
                {coupon.is_active ? "Deactivate" : "Activate"}
              </Button>
            </div>
            {pendingToggleCoupon?.id === coupon.id ? (
              <div
                className="w-full space-y-3 border-t border-border pt-3"
                role="alertdialog"
                aria-labelledby={`toggle-coupon-${coupon.id}`}
              >
                <p id={`toggle-coupon-${coupon.id}`} className="text-sm font-medium">
                  {coupon.is_active ? `Deactivate ${coupon.code}?` : `Activate ${coupon.code}?`}
                </p>
                <p className="text-sm text-muted-foreground">
                  {coupon.is_active
                    ? "New checkouts will reject this code. Existing orders keep their recorded discount."
                    : "Members will be able to apply this code again if it is still within its validity window."}
                </p>
                <div className="flex flex-wrap gap-2">
                  <Button
                    type="button"
                    variant={coupon.is_active ? "destructive" : "default"}
                    disabled={busy}
                    onClick={() =>
                      updateMutation.mutate(
                        {
                          id: coupon.id,
                          payload: couponToUpsertPayload(coupon, !coupon.is_active),
                        },
                        {
                          onSuccess: () => {
                            setPendingToggleId(null);
                            if (editingId === coupon.id) {
                              resetForm();
                            }
                          },
                        },
                      )
                    }
                  >
                    {updateMutation.isPending
                      ? "Saving…"
                      : coupon.is_active
                        ? "Yes, deactivate"
                        : "Yes, activate"}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    disabled={busy}
                    onClick={() => setPendingToggleId(null)}
                  >
                    Keep current status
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
