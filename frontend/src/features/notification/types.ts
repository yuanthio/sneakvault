export type NotificationMeta = {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
};

export type NotificationApiSuccess<T> = {
  success: boolean;
  data: T;
  meta?: NotificationMeta;
};

export type NotificationItem = {
  id: string;
  type: string;
  title: string;
  body: string;
  order_number?: string;
  is_read: boolean;
  read_at?: string | null;
  created_at: string;
};

export type NotificationList = {
  items: NotificationItem[];
  meta?: NotificationMeta;
};

export type UnreadCount = {
  unread_count: number;
};

export type MarkAllReadResult = {
  updated: number;
};
