import { apiRequest } from "./client";
import type { BlockedUser, ReportReason } from "./types";

export function blockUser(userId: string): Promise<void> {
  return apiRequest("/blocks", { method: "POST", body: { userId } });
}

export async function fetchBlocks(): Promise<BlockedUser[]> {
  const response = await apiRequest<{ blocks: BlockedUser[] }>("/blocks");
  return response.blocks;
}

export function unblockUser(userId: string): Promise<void> {
  return apiRequest(`/blocks/${encodeURIComponent(userId)}`, { method: "DELETE" });
}

export function reportUser(userId: string, reason: ReportReason, details: string): Promise<{ id: string }> {
  return apiRequest<{ id: string }>("/reports", {
    method: "POST",
    body: { userId, reason, details: details.trim() || undefined }
  });
}
