import { Platform } from "react-native";
import { api } from "./client";
import type {
  AccountUser,
  AuthSession,
  BlockedUser,
  Conversation,
  ConversationsPage,
  Interest,
  Message,
  MessagesPage,
  MyProfile,
  NotificationsPage,
  Photo,
  Preferences,
  ProfileCard,
  ProfileInput,
  ReportReason,
  Settings,
  SwipeAction,
  SwipeResult
} from "./types";

function query(params: Record<string, string | number | undefined>): string {
  const parts = Object.entries(params)
    .filter(([, value]) => value !== undefined && value !== "")
    .map(([key, value]) => `${key}=${encodeURIComponent(String(value))}`);
  return parts.length ? `?${parts.join("&")}` : "";
}

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    api<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) => api("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  me: () => api<AccountUser>("/me"),
  changePassword: (currentPassword: string, newPassword: string) =>
    api("/me/password", { method: "PUT", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => api("/me", { method: "DELETE", body: { password } })
};

export const profileApi = {
  interests: () => api<{ interests: Interest[] }>("/interests").then((r) => r.interests),
  mine: () => api<MyProfile>("/me/profile"),
  save: (input: ProfileInput) => api<MyProfile>("/me/profile", { method: "PUT", body: input }),
  savePreferences: (prefs: Preferences) => api<MyProfile>("/me/preferences", { method: "PUT", body: prefs }),
  setLocation: (latitude: number, longitude: number) =>
    api<MyProfile>("/me/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => api<MyProfile>("/me/location", { method: "DELETE" }),
  updateSettings: (settings: Partial<Settings>) => api<MyProfile>("/me/settings", { method: "PUT", body: settings }),
  view: (userId: string) => api<ProfileCard>(`/profiles/${userId}`)
};

export type LocalImage = { uri: string; mimeType?: string | null; fileName?: string | null };

async function photoForm(image: LocalImage): Promise<FormData> {
  const form = new FormData();
  const name = image.fileName ?? "photo.jpg";
  const type = image.mimeType ?? "image/jpeg";
  if (Platform.OS === "web") {
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, name);
  } else {
    // React Native's FormData accepts this file descriptor shape.
    form.append("photo", { uri: image.uri, name, type } as unknown as Blob);
  }
  return form;
}

export const photosApi = {
  upload: async (image: LocalImage) =>
    api<{ photos: Photo[] }>("/me/photos", { method: "POST", formData: await photoForm(image) }).then((r) => r.photos),
  replace: async (photoId: string, image: LocalImage) =>
    api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "PUT", formData: await photoForm(image) }).then(
      (r) => r.photos
    ),
  remove: (photoId: string) =>
    api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" }).then((r) => r.photos),
  reorder: (photoIds: string[]) =>
    api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } }).then((r) => r.photos)
};

export const discoveryApi = {
  candidates: (exclude: string[], limit = 10) =>
    api<{ candidates: ProfileCard[] }>(`/discovery/candidates${query({ limit, exclude: exclude.join(",") })}`).then(
      (r) => r.candidates
    ),
  swipe: (targetUserId: string, action: SwipeAction) =>
    api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  unmatch: (matchId: string) => api(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  conversations: (before?: string) => api<ConversationsPage>(`/conversations${query({ before, limit: 30 })}`),
  conversation: (id: string) => api<Conversation>(`/conversations/${id}`),
  messages: (id: string, before?: string) =>
    api<MessagesPage>(`/conversations/${id}/messages${query({ before, limit: 30 })}`),
  send: (id: string, body: string, clientMessageId: string) =>
    api<Message>(`/conversations/${id}/messages`, { method: "POST", body: { body, clientMessageId } }),
  markRead: (id: string) => api(`/conversations/${id}/read`, { method: "POST" }),
  clear: (id: string) => api(`/conversations/${id}`, { method: "DELETE" })
};

export const notificationsApi = {
  list: (before?: string) => api<NotificationsPage>(`/notifications${query({ before, limit: 20 })}`),
  markRead: (id: string) => api(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api("/notifications/read-all", { method: "POST" })
};

export const safetyApi = {
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  block: (userId: string) => api("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    api("/reports", { method: "POST", body: { userId, reason, details } })
};

export const realtimeApi = {
  ticket: () => api<{ ticket: string }>("/realtime/ticket", { method: "POST" }).then((r) => r.ticket)
};
