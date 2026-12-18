import { API_BASE_URL, apiRequest } from "./client";

export async function createRealtimeUrl(): Promise<string> {
  const { ticket } = await apiRequest<{ ticket: string }>("/realtime/ticket", { method: "POST" });
  const wsBase = API_BASE_URL.replace(/^http/, "ws");
  return `${wsBase}/realtime?ticket=${encodeURIComponent(ticket)}`;
}
