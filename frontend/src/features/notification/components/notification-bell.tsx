"use client";

import { Bell } from "@phosphor-icons/react";
import Link from "next/link";
import { useEffect, useId, useRef, useState } from "react";

import { useOverlayPresence } from "@/components/motion/use-overlay-presence";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import { getErrorMessage } from "@/lib/errors";
import { overlayMotionClass, shouldKeepOverlayMounted } from "@/lib/overlay-motion";

import {
  useMarkAllNotificationsReadMutation,
  useMarkNotificationReadMutation,
  useNotificationsQuery,
  useUnreadCountQuery,
} from "../hooks";
import {
  canMarkAllNotificationsRead,
  knownUnreadCount,
  listHasUnread,
  notificationBellLabel,
  unreadBadgeLabel,
  unreadSummaryLabel,
} from "../labels";
import { NotificationListItem } from "./notification-list-item";

const PREVIEW_PAGE_SIZE = 6;

export function NotificationBell() {
  const panelID = useId();
  const rootRef = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const { mounted, reduceMotion } = useOverlayPresence(open);
  const unreadQuery = useUnreadCountQuery();
  const listQuery = useNotificationsQuery(1, PREVIEW_PAGE_SIZE, open || mounted);
  const markRead = useMarkNotificationReadMutation();
  const markAll = useMarkAllNotificationsReadMutation();

  const items = listQuery.data?.items ?? [];
  const unreadCount = knownUnreadCount(unreadQuery.data?.unread_count);
  const badgeCount = unreadCount ?? (listHasUnread(items) ? items.filter((item) => !item.is_read).length : 0);
  const badge = unreadCount === null && unreadQuery.isError && !open ? "!" : unreadBadgeLabel(badgeCount);
  const actionError = markRead.error ?? markAll.error;
  const markAllEnabled = canMarkAllNotificationsRead(unreadCount, items);

  useEffect(() => {
    if (!open) {
      return;
    }
    const onPointerDown = (event: PointerEvent) => {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
      }
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const onMarkRead = (notificationID: string) => {
    markRead.mutate(notificationID);
  };

  return (
    <div ref={rootRef} className="relative">
      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label={notificationBellLabel(badgeCount)}
        aria-expanded={open}
        aria-controls={panelID}
        className="relative"
        onClick={() => setOpen((current) => !current)}
      >
        <Bell size={16} weight={badge ? "fill" : "bold"} />
        {badge ? (
          <Badge
            variant="default"
            className="absolute -right-0.5 -top-0.5 h-4 min-w-4 px-1 text-[0.65rem] tabular-nums"
          >
            {badge}
          </Badge>
        ) : null}
      </Button>

      {shouldKeepOverlayMounted(open, mounted) ? (
        <section
          id={panelID}
          data-slot="header-overlay"
          data-state={open ? "open" : "closed"}
          aria-label="Notifications"
          aria-hidden={!open}
          inert={!open}
          className={`fixed inset-x-4 top-16 z-40 overflow-hidden rounded-xl border border-border bg-white shadow-lg sm:absolute sm:inset-x-auto sm:right-0 sm:top-auto sm:mt-2 sm:w-[22rem] ${overlayMotionClass(open, reduceMotion)}`}
        >
          <div className="flex items-center justify-between gap-3 border-b border-border/70 px-4 py-3">
            <div>
              <p className="font-[family-name:var(--font-display)] text-sm font-bold tracking-tight">
                Notifications
              </p>
              <p className="text-xs text-muted-foreground">
                {unreadQuery.isPending && unreadCount === null
                  ? "Checking unread…"
                  : unreadSummaryLabel(unreadCount, items)}
              </p>
            </div>
            <Button
              type="button"
              variant="outline"
              size="xs"
              disabled={!markAllEnabled || markAll.isPending}
              onClick={() => markAll.mutate()}
            >
              Mark all read
            </Button>
          </div>

          {listQuery.isLoading ? (
            <p className="px-4 py-6 text-sm text-muted-foreground">Loading notifications…</p>
          ) : null}
          {listQuery.isError ? (
            <p className="px-4 py-6 text-sm text-destructive" role="alert">
              {getErrorMessage(listQuery.error, "Unable to load notifications")}
            </p>
          ) : null}
          {actionError ? (
            <p className="px-4 pt-3 text-sm text-destructive" role="alert">
              {getErrorMessage(actionError, "Unable to update notifications")}
            </p>
          ) : null}
          {listQuery.data && items.length === 0 ? (
            <p className="px-4 py-6 text-sm text-muted-foreground">No notifications yet.</p>
          ) : null}
          {items.length > 0 ? (
            <ul className="max-h-[22rem] divide-y divide-border/70 overflow-y-auto">
              {items.map((notification) => (
                <NotificationListItem
                  key={notification.id}
                  notification={notification}
                  marking={markRead.isPending}
                  onMarkRead={onMarkRead}
                  onOpenOrder={() => setOpen(false)}
                />
              ))}
            </ul>
          ) : null}

          <div className="border-t border-border/70 px-3 py-2">
            <Link
              href="/account/notifications"
              onClick={() => setOpen(false)}
              className={buttonVariants({ variant: "ghost", size: "sm", className: "w-full" })}
            >
              View all notifications
            </Link>
          </div>
        </section>
      ) : null}
    </div>
  );
}
