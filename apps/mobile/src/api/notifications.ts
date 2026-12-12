import { apiRequest } from "./client";
import type { Notification, NotificationsPage } from "./types";

export function listNotifications(limit = 30, offset = 0): Promise<NotificationsPage> {
  return apiRequest<NotificationsPage>(`/notifications?limit=${limit}&offset=${offset}`);
}

export function markNotificationRead(notificationId: string): Promise<Notification> {
  return apiRequest<Notification>(`/notifications/${encodeURIComponent(notificationId)}/read`, { method: "POST" });
}

export function markAllNotificationsRead(): Promise<void> {
  return apiRequest("/notifications/read-all", { method: "POST" });
}
