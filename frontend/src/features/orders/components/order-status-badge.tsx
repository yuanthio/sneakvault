import { Badge } from "@/components/ui/badge";

import { orderStatusBadgeVariant, orderStatusLabel } from "../status";

type OrderStatusBadgeProps = {
  status: string;
};

export function OrderStatusBadge({ status }: OrderStatusBadgeProps) {
  return <Badge variant={orderStatusBadgeVariant(status)}>{orderStatusLabel(status)}</Badge>;
}
