import { apiRequest } from "./client";
import type { AppNotification, NotificationsResponse } from "./types";

export function listNotifications(cursor?: string): Promise<NotificationsResponse> {
  const query = cursor ? `?limit=30&cursor=${encodeURIComponent(cursor)}` : "?limit=30";
  return apiRequest<NotificationsResponse>(`/notifications${query}`);
}

export function markNotificationRead(id: string): Promise<AppNotification> {
  return apiRequest<AppNotification>(`/notifications/${id}/read`, { method: "POST" });
}

export function markAllNotificationsRead(): Promise<void> {
  return apiRequest<void>("/notifications/read-all", { method: "POST" });
}
