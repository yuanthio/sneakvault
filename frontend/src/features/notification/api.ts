import { api } from "@/lib/api";

import type {
  MarkAllReadResult,
  NotificationApiSuccess,
  NotificationItem,
  NotificationList,
  UnreadCount,
} from "./types";

export async function listNotifications(page = 1, pageSize = 20): Promise<NotificationList> {
  const { data } = await api.get<NotificationApiSuccess<NotificationItem[]>>(
    `/notifications?page=${page}&page_size=${pageSize}`,
  );
  return { items: data.data ?? [], meta: data.meta };
}

export async function getUnreadCount(): Promise<UnreadCount> {
  const { data } = await api.get<NotificationApiSuccess<UnreadCount>>("/notifications/unread-count");
  return data.data;
}

export async function markNotificationRead(notificationID: string): Promise<NotificationItem> {
  const { data } = await api.put<NotificationApiSuccess<NotificationItem>>(
    `/notifications/${encodeURIComponent(notificationID)}/read`,
  );
  return data.data;
}

export async function markAllNotificationsRead(): Promise<MarkAllReadResult> {
  const { data } = await api.put<NotificationApiSuccess<MarkAllReadResult>>("/notifications/read-all");
  return data.data;
}
