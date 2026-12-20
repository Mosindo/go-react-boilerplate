import { apiRequest } from "./client";
import type { NotificationsPage } from "./types";

export function fetchNotifications(cursor?: string | null, limit = 20): Promise<NotificationsPage> {
  return apiRequest<NotificationsPage>("/notifications", { query: { limit, cursor } });
}

export function markNotificationRead(notificationId: string): Promise<void> {
  return apiRequest(`/notifications/${encodeURIComponent(notificationId)}/read`, { method: "POST" });
}

export function markAllNotificationsRead(): Promise<void> {
  return apiRequest("/notifications/read-all", { method: "POST" });
}
