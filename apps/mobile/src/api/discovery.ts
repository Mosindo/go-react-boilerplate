import { apiRequest, jsonBody } from "./client";
import type { PublicProfile, SwipeAction, SwipeResult } from "./types";

export async function fetchDiscovery(limit = 10): Promise<PublicProfile[]> {
  const payload = await apiRequest<{ profiles: PublicProfile[] }>(`/discovery?limit=${limit}`);
  return payload.profiles;
}

export function swipe(targetUserId: string, action: SwipeAction): Promise<SwipeResult> {
  return apiRequest<SwipeResult>("/discovery/swipes", { method: "POST", body: jsonBody({ targetUserId, action }) });
}
