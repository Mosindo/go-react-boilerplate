import { api } from "./client";
import type { MatchesPage, ProfileCard, SwipeAction, SwipeResult } from "./types";

export const matchingApi = {
  discovery: (limit = 10) => api<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`),
  profile: (userId: string) => api<ProfileCard>(`/profiles/${userId}`),
  swipe: (targetUserId: string, action: SwipeAction) => api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  matches: (cursor?: string | null) => api<MatchesPage>(`/matches?limit=30${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};
