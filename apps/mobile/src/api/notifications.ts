import { apiRequest } from "./client";
import type { AppNotification, Badges, NotificationsPage } from "./types";

export function fetchNotifications(offset = 0): Promise<NotificationsPage> {
  return apiRequest<NotificationsPage>(`/notifications?limit=20&offset=${offset}`);
}

export function markNotificationRead(id: string): Promise<AppNotification> {
  return apiRequest<AppNotification>(`/notifications/${encodeURIComponent(id)}/read`, { method: "POST" });
}

export function markAllNotificationsRead(): Promise<void> {
  return apiRequest("/notifications/read-all", { method: "POST" });
}

export function fetchBadges(): Promise<Badges> {
  return apiRequest<Badges>("/badges");
}
