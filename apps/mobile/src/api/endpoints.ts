import { Platform } from "react-native";
import { api } from "./client";
import type {
  AppNotification,
  AuthSession,
  AuthUser,
  BlockedUser,
  Conversation,
  Interest,
  Message,
  MessagesPage,
  NotificationsPage,
  OwnProfileResponse,
  Photo,
  Preferences,
  ProfileInput,
  PublicProfile,
  ReportReason,
  SwipeResponse
} from "./types";

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    api<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  me: () => api<AuthUser>("/me"),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (code: string, password: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { code, password }, auth: false }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

export const profileApi = {
  interests: async () => (await api<{ interests: Interest[] }>("/interests")).interests,
  own: () => api<OwnProfileResponse>("/profile"),
  update: (input: ProfileInput) => api<OwnProfileResponse>("/profile", { method: "PUT", body: input }),
  updatePreferences: (prefs: Preferences) => api<OwnProfileResponse>("/profile/preferences", { method: "PUT", body: prefs }),
  updateLocation: (latitude: number, longitude: number) =>
    api<OwnProfileResponse>("/profile/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => api<OwnProfileResponse>("/profile/location", { method: "DELETE" }),
  publicProfile: (userId: string) => api<PublicProfile>(`/profiles/${userId}`)
};

async function photoForm(uri: string): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts a file descriptor object.
    form.append("photo", { uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return form;
}

export const photosApi = {
  upload: async (uri: string) =>
    (await api<{ photos: Photo[] }>("/photos", { method: "POST", body: await photoForm(uri), timeoutMs: 60_000 })).photos,
  replace: async (photoId: string, uri: string) =>
    (await api<{ photos: Photo[] }>(`/photos/${photoId}`, { method: "PUT", body: await photoForm(uri), timeoutMs: 60_000 }))
      .photos,
  remove: async (photoId: string) => (await api<{ photos: Photo[] }>(`/photos/${photoId}`, { method: "DELETE" })).photos,
  reorder: async (photoIds: string[]) =>
    (await api<{ photos: Photo[] }>("/photos/order", { method: "PUT", body: { photoIds } })).photos
};

export const discoveryApi = {
  next: async (limit = 10) => (await api<{ profiles: PublicProfile[] }>(`/discovery?limit=${limit}`)).profiles,
  like: (userId: string) => api<SwipeResponse>(`/discovery/${userId}/like`, { method: "POST" }),
  pass: (userId: string) => api<void>(`/discovery/${userId}/pass`, { method: "POST" }),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  list: async () => (await api<{ conversations: Conversation[] }>("/conversations?limit=100")).conversations,
  get: (conversationId: string) => api<Conversation>(`/conversations/${conversationId}`),
  messages: (conversationId: string, before?: string | null) =>
    api<MessagesPage>(
      `/conversations/${conversationId}/messages?limit=40${before ? `&before=${encodeURIComponent(before)}` : ""}`
    ),
  send: (conversationId: string, body: string) =>
    api<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { body } }),
  markRead: (conversationId: string) => api<void>(`/conversations/${conversationId}/read`, { method: "POST" }),
  hide: (conversationId: string) => api<void>(`/conversations/${conversationId}`, { method: "DELETE" })
};

export const notificationsApi = {
  list: (before?: string | null) =>
    api<NotificationsPage>(`/notifications?limit=30${before ? `&before=${encodeURIComponent(before)}` : ""}`),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

export const safetyApi = {
  blocks: async () => (await api<{ blocks: BlockedUser[] }>("/blocks")).blocks,
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export type { AppNotification };
