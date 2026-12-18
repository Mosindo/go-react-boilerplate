import { apiRequest } from "./client";
import type { ProfileCard, SwipeAction, SwipeResponse } from "./types";

export async function getDiscovery(limit = 10): Promise<ProfileCard[]> {
  const res = await apiRequest<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`);
  return res.profiles;
}

export function swipe(targetUserId: string, action: SwipeAction): Promise<SwipeResponse> {
  return apiRequest<SwipeResponse>("/swipes", { method: "POST", body: { targetUserId, action } });
}

export function unmatch(userId: string): Promise<void> {
  return apiRequest<void>(`/matches/${userId}`, { method: "DELETE" });
}
