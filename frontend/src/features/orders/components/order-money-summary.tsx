import { formatDiscountLabel, formatOrderMoneyBreakdown, type OrderMoneyFields } from "../money";

type OrderMoneySummaryProps = OrderMoneyFields & {
  city?: string;
  className?: string;
};

export function OrderMoneySummary({
  items_subtotal,
  shipping_fee,
  discount_amount,
  coupon_code,
  total_amount,
  city,
  className,
}: OrderMoneySummaryProps) {
  const breakdown = formatOrderMoneyBreakdown({
    items_subtotal,
    shipping_fee,
    discount_amount,
    coupon_code,
    total_amount,
  });
  const discountAmount = typeof discount_amount === "number" ? discount_amount : 0;
  const shippingLabel = city ? `Shipping to ${city}` : "Shipping";

  return (
    <dl className={className ?? "space-y-2 text-sm"}>
      <div className="flex items-center justify-between gap-3">
        <dt className="text-muted-foreground">Subtotal</dt>
        <dd className="font-medium tabular-nums">{breakdown.itemsSubtotal}</dd>
      </div>
      {discountAmount > 0 ? (
        <div className="flex items-center justify-between gap-3">
          <dt className="text-muted-foreground">Discount</dt>
          <dd className="font-medium tabular-nums">{formatDiscountLabel(discountAmount, coupon_code)}</dd>
        </div>
      ) : null}
      <div className="flex items-center justify-between gap-3">
        <dt className="text-muted-foreground">{shippingLabel}</dt>
        <dd className="font-medium tabular-nums">{breakdown.shippingFee}</dd>
      </div>
      <div className="flex items-center justify-between gap-3 border-t border-border/70 pt-2">
        <dt className="font-medium">Total</dt>
        <dd className="font-[family-name:var(--font-display)] text-2xl font-bold tabular-nums">
          {breakdown.totalAmount}
        </dd>
      </div>
    </dl>
  );
}
