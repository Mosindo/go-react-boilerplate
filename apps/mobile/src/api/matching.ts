import { apiRequest } from "./client";
import type { PublicProfile, SwipeResult } from "./types";

export async function fetchDiscovery(limit = 10): Promise<PublicProfile[]> {
  const res = await apiRequest<{ profiles: PublicProfile[] }>(`/discovery?limit=${limit}`);
  return res.profiles;
}

export function swipe(targetUserId: string, action: "like" | "pass"): Promise<SwipeResult> {
  return apiRequest<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } });
}

export function unmatch(matchId: string): Promise<void> {
  return apiRequest(`/matches/${encodeURIComponent(matchId)}`, { method: "DELETE" });
}
