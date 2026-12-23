"use client";

import Link from "next/link";
import { useState } from "react";

import { FadeIn } from "@/components/motion/fade-in";
import { Button } from "@/components/ui/button";
import { PageControls } from "@/components/ui/page-controls";
import { useAuthStore } from "@/features/auth/store";
import { getErrorMessage } from "@/lib/errors";

import {
  useMarkAllNotificationsReadMutation,
  useMarkNotificationReadMutation,
  useNotificationsQuery,
  useUnreadCountQuery,
} from "../hooks";
import {
  canMarkAllNotificationsRead,
  knownUnreadCount,
  unreadSummaryLabel,
} from "../labels";
import { NotificationListItem } from "./notification-list-item";

const PAGE_SIZE = 20;

export function NotificationsPanel() {
  const accessToken = useAuthStore((state) => state.accessToken);
  const [page, setPage] = useState(1);
  const notificationsQuery = useNotificationsQuery(page, PAGE_SIZE, Boolean(accessToken));
  const unreadQuery = useUnreadCountQuery();
  const markRead = useMarkNotificationReadMutation();
  const markAll = useMarkAllNotificationsReadMutation();

  const items = notificationsQuery.data?.items ?? [];
  const unreadCount = knownUnreadCount(unreadQuery.data?.unread_count);
  const actionError = markRead.error ?? markAll.error;
  const markAllEnabled = canMarkAllNotificationsRead(unreadCount, items);

  return (
    <FadeIn className="space-y-8">
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
          <p className="text-xs font-semibold uppercase tracking-[0.24em] text-muted-foreground">
            Account
          </p>
          <h1 className="mt-3 font-[family-name:var(--font-display)] text-4xl font-extrabold tracking-tight">
            Notifications
          </h1>
          <p className="mt-2 max-w-lg text-sm text-muted-foreground">
            Order status updates for your purchases.{" "}
            {unreadQuery.isPending && unreadCount === null
              ? "Checking unread…"
              : `${unreadSummaryLabel(unreadCount, items)}.`}
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={!markAllEnabled || markAll.isPending}
          onClick={() => markAll.mutate()}
        >
          Mark all read
        </Button>
      </div>

      {notificationsQuery.isLoading ? (
        <p className="text-sm text-muted-foreground">Loading notifications…</p>
      ) : null}
      {notificationsQuery.isError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(notificationsQuery.error, "Unable to load notifications")}
        </p>
      ) : null}
      {actionError ? (
        <p className="text-sm text-destructive" role="alert">
          {getErrorMessage(actionError, "Unable to update notifications")}
        </p>
      ) : null}

      {notificationsQuery.data && items.length === 0 ? (
        <div className="rounded-xl border border-border/80 px-4 py-8 text-sm text-muted-foreground">
          No notifications yet.{" "}
          <Link href="/account/orders" className="text-foreground underline underline-offset-4">
            View your orders
          </Link>
          .
        </div>
      ) : null}

      {items.length > 0 ? (
        <ul className="divide-y divide-border/70 overflow-hidden rounded-xl border border-border/80">
          {items.map((notification) => (
            <NotificationListItem
              key={notification.id}
              notification={notification}
              marking={markRead.isPending}
              onMarkRead={(notificationID) => markRead.mutate(notificationID)}
            />
          ))}
        </ul>
      ) : null}

      <PageControls
        page={notificationsQuery.data?.meta?.page ?? page}
        totalPages={notificationsQuery.data?.meta?.total_pages ?? 1}
        disabled={notificationsQuery.isPending}
        onPageChange={setPage}
      />
    </FadeIn>
  );
}
