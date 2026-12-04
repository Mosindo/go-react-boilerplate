import { apiRequest } from "./client";
import type { BlockedUser, ReportReason } from "./types";

export function blockUser(userId: string): Promise<void> {
  return apiRequest("/blocks", { method: "POST", body: { userId } });
}

export function unblockUser(userId: string): Promise<void> {
  return apiRequest(`/blocks/${encodeURIComponent(userId)}`, { method: "DELETE" });
}

export async function fetchBlocks(): Promise<BlockedUser[]> {
  const res = await apiRequest<{ blocks: BlockedUser[] }>("/blocks");
  return res.blocks;
}

export function reportUser(userId: string, reason: ReportReason, details: string): Promise<{ id: string }> {
  return apiRequest<{ id: string }>("/reports", { method: "POST", body: { userId, reason, details } });
}
