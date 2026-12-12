import { API_BASE_URL, apiRequest } from "./client";
import type { RealtimeTicket } from "./types";

export function createRealtimeTicket(): Promise<RealtimeTicket> {
  return apiRequest<RealtimeTicket>("/realtime/ticket", { method: "POST" });
}

export function realtimeUrl(ticket: string): string {
  const wsBase = API_BASE_URL.replace(/^http/i, "ws");
  return `${wsBase}/realtime?ticket=${encodeURIComponent(ticket)}`;
}
