import { api } from "./client";
import type {
  BlockedUser,
  DecideResponse,
  Decision,
  DiscoverResponse,
  Interest,
  Match,
  Message,
  MessagesPage,
  MyProfileState,
  NotificationsResponse,
  Photo,
  Preferences,
  ProfileCard,
  ProfileInput,
  ProfileViewResponse,
  ReadEvent,
  ReportReason
} from "./types";
import type { Session } from "../store/session";

type AuthResponse = Session;

// --- Auth -------------------------------------------------------------------

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthResponse>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) => api("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, password: string) =>
    api("/auth/password/reset", { method: "POST", body: { email, code, password }, auth: false }),
  deleteAccount: (password: string) => api("/me", { method: "DELETE", body: { password } })
};

// --- Profile ----------------------------------------------------------------

export const profileApi = {
  mine: () => api<MyProfileState>("/me/profile"),
  interests: () => api<{ interests: Interest[] }>("/interests").then((r) => r.interests),
  save: (input: ProfileInput) => api<MyProfileState>("/me/profile", { method: "PUT", body: input }),
  savePreferences: (prefs: Preferences) => api<MyProfileState>("/me/preferences", { method: "PUT", body: prefs }),
  setLocation: (latitude: number, longitude: number) =>
    api<MyProfileState>("/me/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => api<MyProfileState>("/me/location", { method: "DELETE" }),
  setPrivacy: (privacy: { discoverable?: boolean; showDistance?: boolean }) =>
    api<MyProfileState>("/me/privacy", { method: "PATCH", body: privacy })
};

// --- Photos -----------------------------------------------------------------

type PhotosResponse = { photos: Photo[] };

export const photosApi = {
  upload: (form: FormData) =>
    api<PhotosResponse>("/me/photos", { method: "POST", body: form, timeoutMs: 60_000 }).then((r) => r.photos),
  replace: (photoId: string, form: FormData) =>
    api<PhotosResponse>(`/me/photos/${photoId}`, { method: "PUT", body: form, timeoutMs: 60_000 }).then((r) => r.photos),
  remove: (photoId: string) => api<PhotosResponse>(`/me/photos/${photoId}`, { method: "DELETE" }).then((r) => r.photos),
  reorder: (photoIds: string[]) =>
    api<PhotosResponse>("/me/photos/order", { method: "PUT", body: { photoIds } }).then((r) => r.photos)
};

// --- Discovery & matching ---------------------------------------------------

export const matchingApi = {
  discover: (limit = 10) => api<DiscoverResponse>(`/discover?limit=${limit}`),
  decide: (userId: string, action: Decision) => api<DecideResponse>("/likes", { method: "POST", body: { userId, action } }),
  likesReceived: (offset = 0, limit = 20) =>
    api<{ profiles: ProfileCard[] }>(`/likes/received?limit=${limit}&offset=${offset}`).then((r) => r.profiles),
  matches: (offset = 0, limit = 20) =>
    api<{ matches: Match[] }>(`/matches?limit=${limit}&offset=${offset}`).then((r) => r.matches),
  match: (matchId: string) => api<Match>(`/matches/${matchId}`),
  unmatch: (matchId: string) => api(`/matches/${matchId}`, { method: "DELETE" }),
  profile: (userId: string) => api<ProfileViewResponse>(`/profiles/${userId}`)
};

// --- Chat -------------------------------------------------------------------

export const chatApi = {
  messages: (conversationId: string, before?: string, limit = 30) => {
    const params = new URLSearchParams({ limit: String(limit) });
    if (before) params.set("before", before);
    return api<MessagesPage>(`/conversations/${conversationId}/messages?${params.toString()}`);
  },
  send: (conversationId: string, content: string) =>
    api<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { content } }),
  markRead: (conversationId: string) => api<ReadEvent>(`/conversations/${conversationId}/read`, { method: "POST" })
};

// --- Safety -----------------------------------------------------------------

export const safetyApi = {
  block: (userId: string) => api("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api(`/blocks/${userId}`, { method: "DELETE" }),
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  report: (userId: string, reason: ReportReason, details: string) =>
    api<{ id: string; blocked: boolean }>("/reports", { method: "POST", body: { userId, reason, details } })
};

// --- Notifications ----------------------------------------------------------

export const notificationsApi = {
  list: (offset = 0, limit = 30) => api<NotificationsResponse>(`/notifications?limit=${limit}&offset=${offset}`),
  markRead: (id: string) => api(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api("/notifications/read-all", { method: "POST" })
};
