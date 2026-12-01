import { api } from "./client";
import type { BlockedUser, ReportReason } from "./types";

export function blockUser(userId: string): Promise<void> {
  return api("/blocks", { method: "POST", body: { userId } });
}

export function unblockUser(userId: string): Promise<void> {
  return api(`/blocks/${userId}`, { method: "DELETE" });
}

export async function listBlocks(): Promise<BlockedUser[]> {
  const res = await api<{ blocks: BlockedUser[] }>("/blocks");
  return res.blocks;
}

export function reportUser(userId: string, reason: ReportReason, details: string): Promise<void> {
  return api("/reports", { method: "POST", body: { userId, reason, details } });
}
