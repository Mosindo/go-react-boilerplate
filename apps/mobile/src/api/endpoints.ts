// The only module that knows API paths. UI code calls these functions.
import { api } from "./client";
import type {
  AuthSession,
  AuthUser,
  BlockedUser,
  Conversation,
  ConversationsPage,
  Interest,
  Me,
  Message,
  MessagesPage,
  NotificationsPage,
  Photo,
  Preferences,
  ProfileInput,
  PublicProfile,
  ReportReason,
  SwipeAction,
  SwipeResult
} from "./types";

const q = (params: Record<string, string | number | null | undefined>) => {
  const parts = Object.entries(params)
    .filter(([, v]) => v !== null && v !== undefined && v !== "")
    .map(([k, v]) => `${k}=${encodeURIComponent(String(v))}`);
  return parts.length ? `?${parts.join("&")}` : "";
};

export const authApi = {
  register: (email: string, password: string) => api<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) => api<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  me: () => api<AuthUser>("/me"),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  changePassword: (currentPassword: string, newPassword: string) => api<void>("/me/password", { method: "POST", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

export const profileApi = {
  me: () => api<Me>("/me/profile"),
  update: (input: ProfileInput) => api<Me>("/me/profile", { method: "PUT", body: input }),
  updateLocation: (latitude: number, longitude: number, city?: string) => api<Me>("/me/location", { method: "PUT", body: { latitude, longitude, city } }),
  updatePreferences: (prefs: Preferences) => api<Me>("/me/preferences", { method: "PUT", body: prefs }),
  updatePrivacy: (privacy: { discoverable?: boolean; showDistance?: boolean }) => api<Me>("/me/privacy", { method: "PATCH", body: privacy }),
  interests: () => api<{ interests: Interest[] }>("/interests"),
  view: (userId: string) => api<PublicProfile>(`/profiles/${userId}`)
};

export const photosApi = {
  upload: (form: FormData) => api<{ photos: Photo[] }>("/me/photos", { method: "POST", formData: form }),
  replace: (photoId: string, form: FormData) => api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "PUT", formData: form }),
  remove: (photoId: string) => api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" }),
  reorder: (photoIds: string[]) => api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } })
};

export const discoveryApi = {
  next: (limit = 10) => api<{ profiles: PublicProfile[] }>(`/discovery${q({ limit })}`),
  swipe: (targetUserId: string, action: SwipeAction) => api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  list: (cursor?: string | null) => api<ConversationsPage>(`/conversations${q({ cursor, limit: 30 })}`),
  get: (conversationId: string) => api<Conversation>(`/conversations/${conversationId}`),
  messages: (conversationId: string, cursor?: string | null) => api<MessagesPage>(`/conversations/${conversationId}/messages${q({ cursor, limit: 40 })}`),
  send: (conversationId: string, body: string, clientId: string) =>
    api<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { body, clientId } }),
  markRead: (conversationId: string) => api<void>(`/conversations/${conversationId}/read`, { method: "POST" }),
  clear: (conversationId: string) => api<void>(`/conversations/${conversationId}`, { method: "DELETE" })
};

export const notificationsApi = {
  list: (cursor?: string | null) => api<NotificationsPage>(`/notifications${q({ cursor, limit: 30 })}`),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

export const safetyApi = {
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks"),
  report: (userId: string, reason: ReportReason, details: string) => api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const realtimeApi = {
  ticket: () => api<{ ticket: string; expiresAt: string }>("/realtime/ticket", { method: "POST" })
};
