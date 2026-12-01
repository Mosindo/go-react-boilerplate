import { API_BASE_URL } from "../config";
import { api } from "./client";

export async function realtimeUrl(): Promise<string> {
  const res = await api<{ ticket: string }>("/realtime/ticket", { method: "POST" });
  const base = API_BASE_URL.replace(/^http/, "ws");
  return `${base}/realtime/ws?ticket=${encodeURIComponent(res.ticket)}`;
}
