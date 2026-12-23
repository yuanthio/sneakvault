"use client";

import Link from "next/link";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import {
  formatNotificationTime,
  notificationOrderHref,
  notificationTypeBadgeVariant,
  notificationTypeLabel,
} from "../labels";
import type { NotificationItem } from "../types";

type NotificationListItemProps = {
  notification: NotificationItem;
  marking: boolean;
  onMarkRead: (notificationID: string) => void;
  onOpenOrder?: () => void;
};

export function NotificationListItem({
  notification,
  marking,
  onMarkRead,
  onOpenOrder,
}: NotificationListItemProps) {
  const orderHref = notificationOrderHref(notification.order_number);
  const unread = !notification.is_read;

  const openOrder = () => {
    if (unread) {
      onMarkRead(notification.id);
    }
    onOpenOrder?.();
  };

  return (
    <li className={cn("px-4 py-3.5", unread && "bg-muted/50")}>
      <div className="flex items-start gap-3">
        <span
          aria-hidden
          className={cn(
            "mt-1.5 size-2 shrink-0 rounded-full",
            unread ? "bg-foreground" : "bg-transparent",
          )}
        />
        <div className="min-w-0 flex-1 space-y-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant={notificationTypeBadgeVariant(notification.type)}>
              {notificationTypeLabel(notification.type)}
            </Badge>
            {unread ? <span className="sr-only">Unread</span> : null}
            <time className="text-xs text-muted-foreground" dateTime={notification.created_at}>
              {formatNotificationTime(notification.created_at)}
            </time>
          </div>
          <p className={cn("text-sm", unread ? "font-semibold text-foreground" : "font-medium text-foreground")}>
            {notification.title}
          </p>
          <p className="text-sm text-muted-foreground">{notification.body}</p>
          <div className="flex flex-wrap items-center gap-2 pt-0.5">
            {orderHref ? (
              <Link
                href={orderHref}
                onClick={openOrder}
                className="text-sm font-medium text-foreground underline underline-offset-4"
              >
                View order {notification.order_number}
              </Link>
            ) : null}
            {unread ? (
              <Button
                type="button"
                variant="ghost"
                size="xs"
                disabled={marking}
                onClick={() => onMarkRead(notification.id)}
              >
                Mark as read
              </Button>
            ) : null}
          </div>
        </div>
      </div>
    </li>
  );
}
