"use client";

import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";

// Import the store directly: the auth barrel exports SiteHeader, which renders NotificationBell.
import { useAuthStore } from "@/features/auth/store";
import { getErrorCode } from "@/lib/errors";

import {
  getUnreadCount,
  listNotifications,
  markAllNotificationsRead,
  markNotificationRead,
} from "./api";
import type { NotificationItem, NotificationList, UnreadCount } from "./types";

const NOTIFICATION_POLL_MS = 30_000;
const NOTIFICATION_RATE_LIMIT_POLL_MS = 60_000;
const PAYMENT_NOTIFICATION_REFRESH_MS = [0, 2500, 5000, 10000, 20000, 30000];

function notificationRetry(failureCount: number, error: unknown): boolean {
  if (getErrorCode(error) === "rate_limited") {
    return false;
  }
  return failureCount < 1;
}

function notificationPollInterval(query: { state: { error: unknown } }): number {
  if (getErrorCode(query.state.error) === "rate_limited") {
    return NOTIFICATION_RATE_LIMIT_POLL_MS;
  }
  return NOTIFICATION_POLL_MS;
}

export function refreshNotificationsAfterPayment(queryClient: QueryClient) {
  for (const delay of PAYMENT_NOTIFICATION_REFRESH_MS) {
    if (delay === 0) {
      void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
      continue;
    }
    window.setTimeout(() => {
      void queryClient.invalidateQueries({ queryKey: notificationKeys.all });
    }, delay);
  }
}

export const notificationKeys = {
  all: ["notifications"] as const,
  user: (userID: string) => [...notificationKeys.all, userID] as const,
  list: (userID: string, page: number, pageSize: number) =>
    [...notificationKeys.user(userID), "list", page, pageSize] as const,
  unread: (userID: string) => [...notificationKeys.user(userID), "unread"] as const,
};

function useNotificationUserID(): string | null {
  const accessToken = useAuthStore((state) => state.accessToken);
  const userID = useAuthStore((state) => state.user?.id ?? null);
  return accessToken && userID ? userID : null;
}

export function useNotificationsQuery(page: number, pageSize: number, enabled: boolean) {
  const userID = useNotificationUserID();
  return useQuery({
    queryKey: notificationKeys.list(userID ?? "", page, pageSize),
    queryFn: () => listNotifications(page, pageSize),
    enabled: enabled && Boolean(userID),
    staleTime: 15_000,
    retry: notificationRetry,
    refetchInterval: notificationPollInterval,
    refetchIntervalInBackground: false,
    refetchOnWindowFocus: true,
  });
}

export function useUnreadCountQuery() {
  const userID = useNotificationUserID();
  return useQuery({
    queryKey: notificationKeys.unread(userID ?? ""),
    queryFn: getUnreadCount,
    enabled: Boolean(userID),
    staleTime: 15_000,
    retry: notificationRetry,
    refetchInterval: notificationPollInterval,
    refetchIntervalInBackground: false,
    refetchOnWindowFocus: true,
  });
}

function markListItemRead(list: NotificationList | undefined, notification: NotificationItem): NotificationList | undefined {
  if (!list) {
    return list;
  }
  return {
    ...list,
    items: list.items.map((item) => (item.id === notification.id ? notification : item)),
  };
}

function markListAllRead(list: NotificationList | undefined, readAt: string): NotificationList | undefined {
  if (!list) {
    return list;
  }
  return {
    ...list,
    items: list.items.map((item) =>
      item.is_read ? item : { ...item, is_read: true, read_at: item.read_at ?? readAt },
    ),
  };
}

function refreshNotifications(queryClient: QueryClient, userID: string) {
  void queryClient.invalidateQueries({ queryKey: notificationKeys.user(userID) });
}

export function useMarkNotificationReadMutation() {
  const queryClient = useQueryClient();
  const userID = useNotificationUserID();

  return useMutation({
    mutationFn: (notificationID: string) => markNotificationRead(notificationID),
    onMutate: async (notificationID: string) => {
      if (!userID) {
        return { previousLists: [], previousUnread: undefined, userID };
      }
      await queryClient.cancelQueries({ queryKey: notificationKeys.user(userID) });
      const previousLists = queryClient.getQueriesData<NotificationList>({
        queryKey: [...notificationKeys.user(userID), "list"],
      });
      const previousUnread = queryClient.getQueryData<UnreadCount>(notificationKeys.unread(userID));
      const target = previousLists
        .flatMap(([, list]) => list?.items ?? [])
        .find((item) => item.id === notificationID);
      const readAt = new Date().toISOString();
      if (target && !target.is_read) {
        const marked = { ...target, is_read: true, read_at: readAt };
        queryClient.setQueriesData<NotificationList>(
          { queryKey: [...notificationKeys.user(userID), "list"] },
          (list) => markListItemRead(list, marked),
        );
        if (previousUnread) {
          queryClient.setQueryData<UnreadCount>(notificationKeys.unread(userID), {
            unread_count: Math.max(0, previousUnread.unread_count - 1),
          });
        }
      }
      return { previousLists, previousUnread, userID };
    },
    onError: (_error, _notificationID, context) => {
      if (!context?.userID) {
        return;
      }
      for (const [key, list] of context.previousLists) {
        queryClient.setQueryData(key, list);
      }
      queryClient.setQueryData(notificationKeys.unread(context.userID), context.previousUnread);
    },
    onSuccess: (notification, _notificationID, context) => {
      if (!context.userID) {
        return;
      }
      queryClient.setQueriesData<NotificationList>(
        { queryKey: [...notificationKeys.user(context.userID), "list"] },
        (list) => markListItemRead(list, notification),
      );
    },
    onSettled: (_data, _error, _notificationID, context) => {
      if (context?.userID) {
        refreshNotifications(queryClient, context.userID);
      }
    },
  });
}

export function useMarkAllNotificationsReadMutation() {
  const queryClient = useQueryClient();
  const userID = useNotificationUserID();

  return useMutation({
    mutationFn: markAllNotificationsRead,
    onMutate: async () => {
      if (!userID) {
        return { previousLists: [], previousUnread: undefined, userID };
      }
      await queryClient.cancelQueries({ queryKey: notificationKeys.user(userID) });
      const previousLists = queryClient.getQueriesData<NotificationList>({
        queryKey: [...notificationKeys.user(userID), "list"],
      });
      const previousUnread = queryClient.getQueryData<UnreadCount>(notificationKeys.unread(userID));
      const readAt = new Date().toISOString();
      queryClient.setQueriesData<NotificationList>(
        { queryKey: [...notificationKeys.user(userID), "list"] },
        (list) => markListAllRead(list, readAt),
      );
      queryClient.setQueryData<UnreadCount>(notificationKeys.unread(userID), { unread_count: 0 });
      return { previousLists, previousUnread, userID };
    },
    onError: (_error, _variables, context) => {
      if (!context?.userID) {
        return;
      }
      for (const [key, list] of context.previousLists) {
        queryClient.setQueryData(key, list);
      }
      queryClient.setQueryData(notificationKeys.unread(context.userID), context.previousUnread);
    },
    onSettled: (_data, _error, _variables, context) => {
      if (context?.userID) {
        refreshNotifications(queryClient, context.userID);
      }
    },
  });
}
