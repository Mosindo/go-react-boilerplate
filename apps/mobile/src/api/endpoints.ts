import { Platform } from "react-native";
import { api } from "./client";
import type {
  AuthSession,
  AuthUser,
  BlockedUser,
  Conversation,
  DiscoverResponse,
  Interest,
  LikeReceived,
  MessagesPage,
  Message,
  MyProfile,
  NotificationsPage,
  Photo,
  ProfileInput,
  PublicProfile,
  ReportReason,
  SwipeAction,
  SwipeResponse
} from "./types";

// --- Auth ------------------------------------------------------------------
export const authApi = {
  register: (email: string, password: string) =>
    api<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) => api<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  me: () => api<AuthUser>("/me"),
  forgotPassword: (email: string) => api("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  deleteAccount: (password: string) => api("/me", { method: "DELETE", body: { password } })
};

// --- Profile ---------------------------------------------------------------
export const profileApi = {
  mine: () => api<MyProfile>("/profile"),
  save: (input: ProfileInput) => api<MyProfile>("/profile", { method: "PUT", body: input }),
  setLocation: (latitude: number, longitude: number, city?: string) =>
    api("/profile/location", { method: "PUT", body: { latitude, longitude, city } }),
  clearLocation: () => api("/profile/location", { method: "DELETE" }),
  interests: async () => (await api<{ interests: Interest[] }>("/interests")).interests,
  publicProfile: (userId: string) => api<PublicProfile>(`/profiles/${userId}`)
};

// --- Photos ----------------------------------------------------------------
async function photoForm(uri: string): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts file descriptors in place of Blobs.
    const file = { uri, name: "photo.jpg", type: "image/jpeg" };
    form.append("photo", file as unknown as Blob);
  }
  return form;
}

export const photosApi = {
  upload: async (uri: string) => api<Photo>("/photos", { method: "POST", form: await photoForm(uri), timeoutMs: 60_000 }),
  replace: async (photoId: string, uri: string) =>
    api<Photo>(`/photos/${photoId}`, { method: "PUT", form: await photoForm(uri), timeoutMs: 60_000 }),
  remove: (photoId: string) => api(`/photos/${photoId}`, { method: "DELETE" }),
  reorder: async (photoIds: string[]) => (await api<{ photos: Photo[] }>("/photos/order", { method: "PUT", body: { photoIds } })).photos
};

// --- Discovery & matching --------------------------------------------------
export const discoveryApi = {
  feed: (limit = 10) => api<DiscoverResponse>(`/discover?limit=${limit}`),
  swipe: (targetUserId: string, action: SwipeAction) => api<SwipeResponse>("/swipes", { method: "POST", body: { targetUserId, action } }),
  resetPasses: () => api<{ reset: number }>("/swipes/passes", { method: "DELETE" }),
  likes: async (offset = 0) => (await api<{ likes: LikeReceived[] }>(`/likes?limit=20&offset=${offset}`)).likes
};

// --- Chat ------------------------------------------------------------------
export const chatApi = {
  conversations: async () => (await api<{ conversations: Conversation[] }>("/conversations?limit=50")).conversations,
  conversation: (matchId: string) => api<Conversation>(`/conversations/${matchId}`),
  messages: (matchId: string, before?: string | null) =>
    api<MessagesPage>(`/conversations/${matchId}/messages?limit=30${before ? `&before=${encodeURIComponent(before)}` : ""}`),
  send: (matchId: string, body: string) => api<Message>(`/conversations/${matchId}/messages`, { method: "POST", body: { body } }),
  markRead: (matchId: string) => api(`/conversations/${matchId}/read`, { method: "POST" }),
  clear: (matchId: string) => api(`/conversations/${matchId}/clear`, { method: "POST" }),
  unmatch: (matchId: string) => api(`/matches/${matchId}`, { method: "DELETE" })
};

// --- Notifications ---------------------------------------------------------
export const notificationsApi = {
  list: (before?: string | null) =>
    api<NotificationsPage>(`/notifications?limit=20${before ? `&before=${encodeURIComponent(before)}` : ""}`),
  unreadCount: async () => (await api<{ unreadCount: number }>("/notifications/unread-count")).unreadCount,
  markRead: (id: string) => api(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api("/notifications/read-all", { method: "POST" })
};

// --- Safety ----------------------------------------------------------------
export const safetyApi = {
  blocks: async () => (await api<{ blocks: BlockedUser[] }>("/blocks")).blocks,
  block: (userId: string) => api("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string, block = true) =>
    api("/reports", { method: "POST", body: { userId, reason, details, block } })
};

// --- Realtime --------------------------------------------------------------
export const realtimeApi = {
  ticket: async () => (await api<{ ticket: string }>("/realtime/ticket", { method: "POST" })).ticket
};
