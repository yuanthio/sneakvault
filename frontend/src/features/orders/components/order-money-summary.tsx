import { formatOrderMoneyBreakdown, type OrderMoneyFields } from "../money";

type OrderMoneySummaryProps = OrderMoneyFields & {
  city?: string;
  className?: string;
};

export function OrderMoneySummary({
  items_subtotal,
  shipping_fee,
  total_amount,
  city,
  className,
}: OrderMoneySummaryProps) {
  const formatted = formatOrderMoneyBreakdown({
    items_subtotal,
    shipping_fee,
    total_amount,
  });
  const shippingLabel = city ? `Shipping to ${city}` : "Shipping";

  return (
    <dl className={className ?? "space-y-2 text-sm"}>
      <div className="flex items-center justify-between gap-3">
        <dt className="text-muted-foreground">Subtotal</dt>
        <dd className="font-medium tabular-nums">{formatted.itemsSubtotal}</dd>
      </div>
      <div className="flex items-center justify-between gap-3">
        <dt className="text-muted-foreground">{shippingLabel}</dt>
        <dd className="font-medium tabular-nums">{formatted.shippingFee}</dd>
      </div>
      <div className="flex items-center justify-between gap-3 border-t border-border/70 pt-2">
        <dt className="font-medium">Total</dt>
        <dd className="font-[family-name:var(--font-display)] text-2xl font-bold tabular-nums">
          {formatted.totalAmount}
        </dd>
      </div>
    </dl>
  );
}
