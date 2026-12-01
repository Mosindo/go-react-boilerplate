import { api } from "./client";
import type { MatchSummary, ProfileCard, SwipeResult } from "./types";

export async function discover(limit = 10): Promise<ProfileCard[]> {
  const res = await api<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`);
  return res.profiles;
}

export function swipe(targetUserId: string, action: "like" | "pass"): Promise<SwipeResult> {
  return api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } });
}

export function resetPasses(): Promise<{ reset: number }> {
  return api<{ reset: number }>("/swipes/passes", { method: "DELETE" });
}

export async function listMatches(limit = 50, offset = 0): Promise<MatchSummary[]> {
  const res = await api<{ matches: MatchSummary[] }>(`/matches?limit=${limit}&offset=${offset}`);
  return res.matches;
}

export function getMatch(matchId: string): Promise<MatchSummary> {
  return api<MatchSummary>(`/matches/${matchId}`);
}

export function unmatch(matchId: string): Promise<void> {
  return api(`/matches/${matchId}`, { method: "DELETE" });
}
