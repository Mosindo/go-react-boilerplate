import { api } from "./client";
import type { AppNotification } from "./types";

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
};

export function listNotifications(limit = 50): Promise<NotificationsPage> {
  return api<NotificationsPage>(`/notifications?limit=${limit}`);
}

export function markNotificationRead(id: string): Promise<AppNotification> {
  return api<AppNotification>(`/notifications/${id}/read`, { method: "POST" });
}

export function markAllNotificationsRead(): Promise<void> {
  return api("/notifications/read-all", { method: "POST" });
}
