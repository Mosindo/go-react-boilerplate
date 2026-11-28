import { api } from "./client";
import type { AppNotification, NotificationsPage } from "./types";

export const notificationsApi = {
  list: (cursor?: string | null) => api<NotificationsPage>(`/notifications?limit=30${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`),
  unreadCount: () => api<{ unreadCount: number }>("/notifications/unread-count"),
  markRead: (id: string) => api<AppNotification>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};
