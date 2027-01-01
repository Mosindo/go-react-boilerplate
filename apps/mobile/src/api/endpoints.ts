import { api } from "./client";
import type {
  AppNotification,
  AuthResponse,
  BlockedUser,
  Conversation,
  EndedMatch,
  Interest,
  LikedProfile,
  Me,
  MessagesPage,
  Message,
  OwnProfile,
  Page,
  Photo,
  Preferences,
  ProfileInput,
  PublicProfile,
  ReportReason,
  SwipeAction,
  SwipeResponse
} from "./types";

// --- Auth -------------------------------------------------------------------

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthResponse>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) => api<AuthResponse>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, password: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { email, code, password }, auth: false }),
  me: () => api<Me>("/me"),
  changePassword: (currentPassword: string, newPassword: string) =>
    api<void>("/me/password", { method: "PUT", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

// --- Profile ----------------------------------------------------------------

export const profileApi = {
  interests: async () => (await api<{ interests: Interest[] }>("/interests", { auth: false })).interests,
  getOwn: () => api<OwnProfile>("/me/profile"),
  upsert: (input: ProfileInput) => api<OwnProfile>("/me/profile", { method: "PUT", body: input }),
  updatePreferences: (prefs: Preferences) => api<OwnProfile>("/me/preferences", { method: "PUT", body: prefs }),
  updateLocation: (latitude: number, longitude: number, city?: string) =>
    api<OwnProfile>("/me/location", { method: "PUT", body: { latitude, longitude, city } }),
  clearLocation: () => api<OwnProfile>("/me/location", { method: "DELETE" }),
  updateInterests: (interests: string[]) => api<OwnProfile>("/me/interests", { method: "PUT", body: { interests } }),
  updateSettings: (isVisible: boolean, showDistance: boolean) =>
    api<OwnProfile>("/me/settings", { method: "PUT", body: { isVisible, showDistance } }),
  getPublic: (userId: string) => api<PublicProfile>(`/profiles/${userId}`)
};

// --- Photos -----------------------------------------------------------------

const UPLOAD_TIMEOUT_MS = 60_000;

export const photosApi = {
  upload: async (form: FormData) =>
    (await api<{ photos: Photo[] }>("/me/photos", { method: "POST", form, timeoutMs: UPLOAD_TIMEOUT_MS })).photos,
  replace: async (photoId: string, form: FormData) =>
    (await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "PUT", form, timeoutMs: UPLOAD_TIMEOUT_MS })).photos,
  remove: async (photoId: string) => (await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" })).photos,
  reorder: async (photoIds: string[]) => (await api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } })).photos
};

// --- Discovery --------------------------------------------------------------

export const discoveryApi = {
  feed: async (exclude: string[]) =>
    (await api<{ profiles: PublicProfile[] }>("/discover", { query: { limit: 10, exclude: exclude.slice(-50).join(",") } })).profiles,
  swipe: (targetUserId: string, action: SwipeAction) => api<SwipeResponse>("/swipes", { method: "POST", body: { targetUserId, action } }),
  undoSwipe: (targetUserId: string) => api<void>(`/swipes/${targetUserId}`, { method: "DELETE" }),
  likes: async (cursor?: string | null): Promise<Page<LikedProfile>> => {
    const data = await api<{ profiles: LikedProfile[]; nextCursor: string | null }>("/likes", { query: { cursor } });
    return { items: data.profiles, nextCursor: data.nextCursor };
  },
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

// --- Chat -------------------------------------------------------------------

export const chatApi = {
  conversations: async (cursor?: string | null): Promise<Page<Conversation>> => {
    const data = await api<{ conversations: Conversation[]; nextCursor: string | null }>("/conversations", {
      query: { cursor }
    });
    return { items: data.conversations, nextCursor: data.nextCursor };
  },
  conversation: (id: string) => api<Conversation>(`/conversations/${id}`),
  messages: (id: string, cursor?: string | null) => api<MessagesPage>(`/conversations/${id}/messages`, { query: { cursor, limit: 30 } }),
  /** clientId identifies the message: sending again with the same one never delivers it twice. */
  send: (id: string, body: string, clientId: string) =>
    api<Message>(`/conversations/${id}/messages`, { method: "POST", body: { body, clientId } }),
  markRead: (id: string) => api<void>(`/conversations/${id}/read`, { method: "POST" }),
  hide: (id: string) => api<void>(`/conversations/${id}`, { method: "DELETE" })
};

// --- Safety -----------------------------------------------------------------

export const safetyApi = {
  blocks: async () => (await api<{ blocks: BlockedUser[] }>("/blocks")).blocks,
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  endedMatches: async () => (await api<{ matches: EndedMatch[] }>("/matches/ended")).matches,
  report: (userId: string, reason: ReportReason, details: string) =>
    api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

// --- Notifications ----------------------------------------------------------

export const notificationsApi = {
  list: async (cursor?: string | null): Promise<Page<AppNotification>> => {
    const data = await api<{ notifications: AppNotification[]; nextCursor: string | null }>("/notifications", {
      query: { cursor }
    });
    return { items: data.notifications, nextCursor: data.nextCursor };
  },
  unreadCount: async () => (await api<{ unread: number }>("/notifications/unread-count")).unread,
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" }),
  registerPushToken: (token: string) => api<void>("/me/push-token", { method: "PUT", body: { token } })
};
