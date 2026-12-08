import { api } from "./client";
import type {
  BlockedUser,
  MatchSummary,
  MatchesPage,
  Message,
  MessagesPage,
  NotificationsPage,
  ProfileCard,
  ReportReason,
  SwipeAction,
  SwipeResult
} from "./types";

export const discoveryApi = {
  candidates: (limit = 10) => api<{ candidates: ProfileCard[] }>(`/discovery/candidates?limit=${limit}`).then((r) => r.candidates),
  swipe: (targetUserId: string, action: SwipeAction) =>
    api<SwipeResult>("/discovery/swipes", { method: "POST", body: { targetUserId, action } }),
  resetPasses: () => api<{ restored: number }>("/discovery/passes", { method: "DELETE" })
};

export const chatApi = {
  matches: (cursor?: string | null) => api<MatchesPage>(`/matches?limit=20${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`),
  match: (matchId: string) => api<MatchSummary>(`/matches/${matchId}`),
  messages: (matchId: string, before?: string | null) =>
    api<MessagesPage>(`/matches/${matchId}/messages?limit=30${before ? `&before=${before}` : ""}`),
  send: (matchId: string, body: string) => api<Message>(`/matches/${matchId}/messages`, { method: "POST", body: { body } }),
  markRead: (matchId: string) => api<{ readAt: string }>(`/matches/${matchId}/read`, { method: "POST" }),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const notificationsApi = {
  list: (cursor?: string | null) =>
    api<NotificationsPage>(`/notifications?limit=20${cursor ? `&cursor=${encodeURIComponent(cursor)}` : ""}`),
  unreadCount: () => api<{ count: number }>("/notifications/unread-count").then((r) => r.count),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

export const safetyApi = {
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const realtimeApi = {
  ticket: () => api<{ ticket: string; expiresIn: number }>("/realtime/ticket", { method: "POST" })
};
