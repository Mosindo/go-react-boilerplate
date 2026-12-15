import { Platform } from "react-native";
import { api } from "./client";
import type {
  AppNotification,
  AuthResponse,
  BlockedUser,
  Interest,
  Match,
  MessagesPage,
  Message,
  NotificationsPage,
  OwnProfile,
  Photo,
  Preferences,
  Privacy,
  ProfileCard,
  ReportReason,
  SwipeAction,
  SwipeResult,
  User
} from "./types";

// Every network call of the app goes through this module (no fetch in UI).

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthResponse>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  me: () => api<User>("/me"),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: string;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
};

type ProfileEnvelope = { profile: OwnProfile };

export const profileApi = {
  interests: async () => (await api<{ interests: Interest[] }>("/interests")).interests,
  mine: async () => (await api<ProfileEnvelope>("/me/profile")).profile,
  save: async (input: ProfileInput) => (await api<ProfileEnvelope>("/me/profile", { method: "PUT", body: input })).profile,
  savePreferences: async (prefs: Preferences) =>
    (await api<ProfileEnvelope>("/me/preferences", { method: "PUT", body: prefs })).profile,
  savePrivacy: async (privacy: Privacy) => (await api<ProfileEnvelope>("/me/privacy", { method: "PUT", body: privacy })).profile,
  saveLocation: async (latitude: number, longitude: number) =>
    (await api<ProfileEnvelope>("/me/location", { method: "PUT", body: { latitude, longitude } })).profile,
  clearLocation: async () => (await api<ProfileEnvelope>("/me/location", { method: "DELETE" })).profile,
  card: async (userId: string) => (await api<{ profile: ProfileCard }>(`/profiles/${userId}`)).profile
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

type PhotosEnvelope = { photos: Photo[] };

export const photosApi = {
  upload: async (uri: string) => (await api<PhotosEnvelope>("/me/photos", { method: "POST", body: await photoForm(uri) })).photos,
  replace: async (photoId: string, uri: string) =>
    (await api<PhotosEnvelope>(`/me/photos/${photoId}`, { method: "PUT", body: await photoForm(uri) })).photos,
  remove: async (photoId: string) => (await api<PhotosEnvelope>(`/me/photos/${photoId}`, { method: "DELETE" })).photos,
  reorder: async (photoIds: string[]) =>
    (await api<PhotosEnvelope>("/me/photos/order", { method: "PUT", body: { photoIds } })).photos
};

export const matchingApi = {
  discovery: async (limit = 10) => (await api<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`)).profiles,
  swipe: (targetUserId: string, action: SwipeAction) =>
    api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  matches: (offset = 0, limit = 30) => api<{ matches: Match[]; hasMore: boolean }>(`/matches?limit=${limit}&offset=${offset}`),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  messages: (matchId: string, before?: string, limit = 30) =>
    api<MessagesPage>(`/matches/${matchId}/messages?limit=${limit}${before ? `&before=${before}` : ""}`),
  send: async (matchId: string, body: string) =>
    (await api<{ message: Message }>(`/matches/${matchId}/messages`, { method: "POST", body: { body } })).message,
  markRead: (matchId: string) => api<void>(`/matches/${matchId}/read`, { method: "POST" }),
  hide: (matchId: string) => api<void>(`/matches/${matchId}/hide`, { method: "POST" })
};

export const safetyApi = {
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  blocked: async () => (await api<{ blocks: BlockedUser[] }>("/blocks")).blocks,
  report: (userId: string, reason: ReportReason, details: string) =>
    api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const notificationsApi = {
  list: (offset = 0, limit = 20) => api<NotificationsPage>(`/notifications?limit=${limit}&offset=${offset}`),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

export const realtimeApi = {
  ticket: () => api<{ ticket: string; expiresIn: number }>("/realtime/ticket", { method: "POST" })
};

export type { AppNotification };
