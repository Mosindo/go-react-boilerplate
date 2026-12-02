import { Platform } from "react-native";
import { api } from "./client";
import type {
  AccountUser,
  AppNotification,
  AuthResponse,
  Badges,
  BlockedUser,
  Conversation,
  Interest,
  Message,
  MessagesPage,
  MyProfile,
  Paginated,
  Photo,
  Preferences,
  ProfileInput,
  PublicProfile,
  ReceivedLike,
  ReportReason,
  SwipeAction,
  SwipeResult
} from "./types";

const q = (params: Record<string, string | number | undefined>) => {
  const entries = Object.entries(params).filter(([, v]) => v !== undefined && v !== "");
  if (entries.length === 0) return "";
  return "?" + entries.map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`).join("&");
};

export const authApi = {
  register: (email: string, password: string) => api<AuthResponse>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) => api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, password: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { email, code, password }, auth: false }),
  me: () => api<AccountUser>("/me"),
  changePassword: (currentPassword: string, newPassword: string) => api<void>("/me/password", { method: "POST", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

export const profileApi = {
  interests: () => api<{ interests: Interest[] }>("/interests").then((r) => r.interests),
  mine: () => api<MyProfile>("/me/profile"),
  update: (input: ProfileInput) => api<MyProfile>("/me/profile", { method: "PUT", body: input }),
  updatePreferences: (prefs: Preferences) => api<MyProfile>("/me/preferences", { method: "PUT", body: prefs }),
  updateLocation: (latitude: number, longitude: number) => api<void>("/me/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => api<void>("/me/location", { method: "DELETE" }),
  updatePrivacy: (privacy: { isVisible?: boolean; showDistance?: boolean }) => api<MyProfile>("/me/privacy", { method: "PATCH", body: privacy }),
  publicProfile: (userId: string) => api<PublicProfile>(`/profiles/${userId}`)
};

async function photoForm(uri: string): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts a { uri, name, type } descriptor for files.
    const file = { uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob;
    form.append("photo", file);
  }
  return form;
}

export const photosApi = {
  upload: async (uri: string) => api<Photo>("/me/photos", { method: "POST", form: await photoForm(uri), timeoutMs: 60_000 }),
  replace: async (photoId: string, uri: string) => api<Photo>(`/me/photos/${photoId}`, { method: "PUT", form: await photoForm(uri), timeoutMs: 60_000 }),
  remove: (photoId: string) => api<void>(`/me/photos/${photoId}`, { method: "DELETE" }),
  reorder: (photoIds: string[]) => api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } }).then((r) => r.photos)
};

export const discoveryApi = {
  feed: (limit = 10) => api<{ profiles: PublicProfile[] }>(`/discovery${q({ limit })}`).then((r) => r.profiles),
  swipe: (targetUserId: string, action: SwipeAction) => api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  receivedLikes: (cursor?: string) => api<Paginated<"likes", ReceivedLike>>(`/likes/received${q({ cursor, limit: 30 })}`),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  conversations: (cursor?: string) => api<Paginated<"conversations", Conversation>>(`/conversations${q({ cursor, limit: 30 })}`),
  conversation: (id: string) => api<Conversation>(`/conversations/${id}`),
  messages: (id: string, cursor?: string) => api<MessagesPage>(`/conversations/${id}/messages${q({ cursor, limit: 30 })}`),
  send: (id: string, body: string) => api<Message>(`/conversations/${id}/messages`, { method: "POST", body: { body } }),
  markRead: (id: string) => api<{ readAt: string }>(`/conversations/${id}/read`, { method: "POST" }),
  hide: (id: string) => api<void>(`/conversations/${id}`, { method: "DELETE" })
};

export const safetyApi = {
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) => api<{ id: string }>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const notificationsApi = {
  list: (cursor?: string) => api<Paginated<"notifications", AppNotification>>(`/notifications${q({ cursor, limit: 30 })}`),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" }),
  badges: () => api<Badges>("/me/badges")
};

export const realtimeApi = {
  ticket: () => api<{ ticket: string; expiresAt: string }>("/realtime/ticket", { method: "POST" })
};
