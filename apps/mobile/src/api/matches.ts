import { apiRequest, jsonBody } from "./client";
import type { MatchSummary, Message, MessagesPage } from "./types";

export async function listMatches(limit = 50, offset = 0): Promise<MatchSummary[]> {
  const payload = await apiRequest<{ matches: MatchSummary[] }>(`/matches?limit=${limit}&offset=${offset}`);
  return payload.matches;
}

export function fetchMatch(matchId: string): Promise<MatchSummary> {
  return apiRequest<MatchSummary>(`/matches/${encodeURIComponent(matchId)}`);
}

export function unmatch(matchId: string): Promise<void> {
  return apiRequest(`/matches/${encodeURIComponent(matchId)}`, { method: "DELETE" });
}

export function listMessages(matchId: string, before?: string, limit = 30): Promise<MessagesPage> {
  const query = new URLSearchParams({ limit: String(limit) });
  if (before) {
    query.set("before", before);
  }
  return apiRequest<MessagesPage>(`/matches/${encodeURIComponent(matchId)}/messages?${query.toString()}`);
}

export function sendMessage(matchId: string, body: string): Promise<Message> {
  return apiRequest<Message>(`/matches/${encodeURIComponent(matchId)}/messages`, {
    method: "POST",
    body: jsonBody({ body })
  });
}

export function markConversationRead(matchId: string): Promise<void> {
  return apiRequest(`/matches/${encodeURIComponent(matchId)}/read`, { method: "POST" });
}

export function hideConversation(matchId: string): Promise<void> {
  return apiRequest(`/matches/${encodeURIComponent(matchId)}/hide`, { method: "POST" });
}
