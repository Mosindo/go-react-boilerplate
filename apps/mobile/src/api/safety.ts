import { apiRequest, jsonBody } from "./client";
import type { BlockedUser, ReportReason } from "./types";

export function blockUser(userId: string): Promise<void> {
  return apiRequest("/blocks", { method: "POST", body: jsonBody({ userId }) });
}

export async function listBlocks(): Promise<BlockedUser[]> {
  const payload = await apiRequest<{ blocks: BlockedUser[] }>("/blocks");
  return payload.blocks;
}

export function unblockUser(userId: string): Promise<void> {
  return apiRequest(`/blocks/${encodeURIComponent(userId)}`, { method: "DELETE" });
}

export function reportUser(userId: string, reason: ReportReason, details?: string): Promise<{ id: string }> {
  return apiRequest<{ id: string }>("/reports", {
    method: "POST",
    body: jsonBody({ userId, reason, details: details?.trim() || undefined })
  });
}
