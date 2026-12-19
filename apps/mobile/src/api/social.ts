import { apiRequest } from "./client";
import type {
  AppNotification,
  Badges,
  BlockedUser,
  MatchDetail,
  MatchSummary,
  Message,
  MessagesPage,
  ProfileCard,
  ReadReceipt,
  ReportReason,
  SwipeDirection,
  SwipeResult
} from "./types";

export const discoveryApi = {
  feed: async (limit = 10) => (await apiRequest<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`)).profiles,
  swipe: (targetUserId: string, direction: SwipeDirection) =>
    apiRequest<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, direction } })
};

export const matchesApi = {
  list: (offset = 0, limit = 30) =>
    apiRequest<{ matches: MatchSummary[]; hasMore: boolean }>(`/matches?limit=${limit}&offset=${offset}`),
  get: (matchId: string) => apiRequest<MatchDetail>(`/matches/${matchId}`),
  messages: (matchId: string, before?: string, limit = 30) => {
    const query = new URLSearchParams({ limit: String(limit) });
    if (before) {
      query.set("before", before);
    }
    return apiRequest<MessagesPage>(`/matches/${matchId}/messages?${query.toString()}`);
  },
  send: (matchId: string, body: string) =>
    apiRequest<Message>(`/matches/${matchId}/messages`, { method: "POST", body: { body } }),
  markRead: (matchId: string) => apiRequest<ReadReceipt>(`/matches/${matchId}/read`, { method: "POST" }),
  clear: (matchId: string) => apiRequest<void>(`/matches/${matchId}/messages`, { method: "DELETE" }),
  unmatch: (matchId: string) => apiRequest<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const safetyApi = {
  blocks: async () => (await apiRequest<{ blocks: BlockedUser[] }>("/blocks")).blocks,
  block: (userId: string) => apiRequest<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => apiRequest<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    apiRequest<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const notificationsApi = {
  list: (offset = 0, limit = 20) =>
    apiRequest<{ notifications: AppNotification[]; hasMore: boolean }>(
      `/notifications?limit=${limit}&offset=${offset}`
    ),
  markRead: (id: string) => apiRequest<AppNotification>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => apiRequest<void>("/notifications/read-all", { method: "POST" }),
  badges: () => apiRequest<Badges>("/badges")
};

export const realtimeApi = {
  ticket: () => apiRequest<{ ticket: string; expiresIn: number }>("/realtime/ticket", { method: "POST" })
};
