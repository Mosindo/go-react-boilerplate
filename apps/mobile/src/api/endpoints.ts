import { api } from "./client";
import type {
  AuthResponse,
  BlockedUser,
  Interest,
  MatchSummary,
  Me,
  Message,
  MessagesPage,
  NotificationsPage,
  OwnProfile,
  Photo,
  Preferences,
  Privacy,
  ProfileCard,
  ProfileInput,
  ReadReceipt,
  ReportReason,
  SwipeAction,
  SwipeResult
} from "./types";

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthResponse>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  me: () => api<Me>("/me"),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  changePassword: (currentPassword: string, newPassword: string) =>
    api<void>("/me/password", { method: "PUT", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

export const profileApi = {
  interests: () => api<{ interests: Interest[] }>("/interests").then((r) => r.interests),
  getOwn: () => api<OwnProfile>("/profile/me"),
  save: (input: ProfileInput) => api<OwnProfile>("/profile/me", { method: "PUT", body: input }),
  savePreferences: (prefs: Preferences) => api<OwnProfile>("/profile/me/preferences", { method: "PUT", body: prefs }),
  savePrivacy: (privacy: Partial<Privacy>) => api<OwnProfile>("/profile/me/privacy", { method: "PUT", body: privacy }),
  saveLocation: (location: { latitude: number | null; longitude: number | null; city: string }) =>
    api<OwnProfile>("/profile/me/location", { method: "PUT", body: location }),
  getCard: (userId: string) => api<ProfileCard>(`/profiles/${userId}`)
};

export const photosApi = {
  upload: (form: FormData) => api<{ photos: Photo[] }>("/profile/me/photos", { method: "POST", form }).then((r) => r.photos),
  replace: (photoId: string, form: FormData) =>
    api<{ photos: Photo[] }>(`/profile/me/photos/${photoId}`, { method: "PUT", form }).then((r) => r.photos),
  remove: (photoId: string) => api<{ photos: Photo[] }>(`/profile/me/photos/${photoId}`, { method: "DELETE" }).then((r) => r.photos),
  reorder: (photoIds: string[]) =>
    api<{ photos: Photo[] }>("/profile/me/photos/order", { method: "PUT", body: { photoIds } }).then((r) => r.photos)
};

export const discoveryApi = {
  feed: (limit = 10) => api<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`).then((r) => r.profiles),
  swipe: (targetUserId: string, action: SwipeAction) =>
    api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  resetPasses: () => api<{ reset: number }>("/swipes/passes/reset", { method: "POST" })
};

export const matchesApi = {
  list: (offset = 0, limit = 30) =>
    api<{ matches: MatchSummary[] }>(`/matches?limit=${limit}&offset=${offset}`).then((r) => r.matches),
  get: (matchId: string) => api<MatchSummary>(`/matches/${matchId}`),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" }),
  messages: (matchId: string, before?: string, limit = 30) =>
    api<MessagesPage>(`/matches/${matchId}/messages?limit=${limit}${before ? `&before=${before}` : ""}`),
  send: (matchId: string, body: string, clientId: string) =>
    api<Message>(`/matches/${matchId}/messages`, { method: "POST", body: { body, clientId } }),
  markRead: (matchId: string) => api<ReadReceipt>(`/matches/${matchId}/read`, { method: "POST" })
};

export const safetyApi = {
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const notificationsApi = {
  list: (offset = 0, limit = 20) => api<NotificationsPage>(`/notifications?limit=${limit}&offset=${offset}`),
  unreadCount: () => api<{ unreadCount: number }>("/notifications/unread-count").then((r) => r.unreadCount),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

export const realtimeApi = {
  ticket: () => api<{ ticket: string; expiresIn: number }>("/realtime/ticket", { method: "POST" })
};
