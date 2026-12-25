"use client";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

import type { CouponQuoteStatus } from "../coupon";

type CheckoutCouponFieldProps = {
  draft: string;
  appliedCode: string;
  status: CouponQuoteStatus;
  error: string | null;
  disabled: boolean;
  onDraftChange: (value: string) => void;
  onApply: () => void;
  onRemove: () => void;
};

export function CheckoutCouponField({
  draft,
  appliedCode,
  status,
  error,
  disabled,
  onDraftChange,
  onApply,
  onRemove,
}: CheckoutCouponFieldProps) {
  return (
    <div className="space-y-3 rounded-xl border border-border/80 px-4 py-4">
      <div>
        <Label htmlFor="checkout-coupon">Coupon code</Label>
        <p className="mt-1 text-xs text-muted-foreground">
          Discount is calculated on the server from the product subtotal. Shipping is not discounted.
        </p>
      </div>
      <div className="flex flex-col gap-2 sm:flex-row">
        <Input
          id="checkout-coupon"
          value={draft}
          autoComplete="off"
          spellCheck={false}
          maxLength={40}
          disabled={disabled}
          placeholder="SAVE10"
          onChange={(event) => onDraftChange(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Enter") {
              event.preventDefault();
              onApply();
            }
          }}
        />
        <div className="flex gap-2">
          <Button type="button" variant="outline" disabled={disabled} onClick={onApply}>
            Apply
          </Button>
          {appliedCode ? (
            <Button type="button" variant="outline" disabled={disabled} onClick={onRemove}>
              Remove
            </Button>
          ) : null}
        </div>
      </div>
      {status === "pending" && appliedCode ? (
        <p className="text-sm text-muted-foreground" role="status">
          Coupon {appliedCode} is not confirmed yet. The discount appears after a successful server quote.
        </p>
      ) : null}
      {status === "applied" && appliedCode && !error ? (
        <p className="text-sm text-foreground" role="status">
          Applied coupon {appliedCode}. Totals below come from the latest server quote.
        </p>
      ) : null}
      {error ? (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}
