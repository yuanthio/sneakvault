import { isFulfillmentStatus } from "../status";

type OrderFulfillmentInfoProps = {
  status: string;
  trackingNumber?: string;
  shippedAt?: string | null;
  className?: string;
};

export function OrderFulfillmentInfo({
  status,
  trackingNumber,
  shippedAt,
  className = "space-y-2 rounded-xl border border-border/80 px-4 py-3 text-sm",
}: OrderFulfillmentInfoProps) {
  if (!isFulfillmentStatus(status) && !trackingNumber && !shippedAt) {
    return null;
  }

  return (
    <section className={className}>
      <h2 className="font-medium text-foreground">Fulfillment</h2>
      {trackingNumber ? (
        <p className="text-muted-foreground">
          Tracking number: <span className="font-medium text-foreground">{trackingNumber}</span>
        </p>
      ) : null}
      {shippedAt ? (
        <p className="text-muted-foreground">
          Shipped at: {new Date(shippedAt).toLocaleString("id-ID")}
        </p>
      ) : null}
      {!trackingNumber && isFulfillmentStatus(status) ? (
        <p className="text-muted-foreground">Tracking number will appear once the order is shipped.</p>
      ) : null}
    </section>
  );
}
