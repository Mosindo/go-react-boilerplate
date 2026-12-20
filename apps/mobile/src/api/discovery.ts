import { apiRequest } from "./client";
import type { Page, PublicProfile, SwipeAction, SwipeResult } from "./types";

export async function fetchDiscovery(limit = 10): Promise<PublicProfile[]> {
  const response = await apiRequest<{ profiles: PublicProfile[] }>("/discovery", { query: { limit } });
  return response.profiles;
}

export function fetchPublicProfile(userId: string): Promise<PublicProfile> {
  return apiRequest<PublicProfile>(`/profiles/${encodeURIComponent(userId)}`);
}

export function swipe(targetUserId: string, action: SwipeAction): Promise<SwipeResult> {
  return apiRequest<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } });
}

export async function fetchLikesReceived(cursor?: string | null, limit = 20): Promise<Page<PublicProfile>> {
  const response = await apiRequest<{ profiles: PublicProfile[]; nextCursor: string | null }>(
    "/likes/received",
    { query: { limit, cursor } }
  );
  return { items: response.profiles, nextCursor: response.nextCursor };
}
