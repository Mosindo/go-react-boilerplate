import { api } from "./client";
import type {
  AppNotification,
  AuthSession,
  AuthUser,
  BlockedUser,
  Conversation,
  Interest,
  Message,
  MessagePage,
  MyProfile,
  Photo,
  Preferences,
  ProfileCard,
  ProfileInput,
  ReportReason,
  SwipeAction,
  SwipeResult
} from "./types";

type RawSession = { accessToken: string; refreshToken: string; user: AuthUser };
const toSession = (r: RawSession): AuthSession => ({ accessToken: r.accessToken, refreshToken: r.refreshToken, user: r.user });

// ---- Auth & account ----
export const authApi = {
  register: (email: string, password: string) =>
    api<RawSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }).then(toSession),
  login: (email: string, password: string) =>
    api<RawSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }).then(toSession),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) => api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api<RawSession>("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }).then(toSession),
  me: () => api<AuthUser>("/me"),
  changePassword: (currentPassword: string, newPassword: string) =>
    api<void>("/me/password", { method: "PUT", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

// ---- Profile ----
export const profileApi = {
  get: () => api<MyProfile>("/me/profile"),
  save: (input: ProfileInput) => api<MyProfile>("/me/profile", { method: "PUT", body: input }),
  interests: () => api<{ interests: Interest[] }>("/interests").then((r) => r.interests),
  preferences: () => api<Preferences>("/me/preferences"),
  savePreferences: (p: Preferences) => api<Preferences>("/me/preferences", { method: "PUT", body: p }),
  savePrivacy: (p: { isVisible?: boolean; hideDistance?: boolean }) => api<MyProfile>("/me/privacy", { method: "PUT", body: p }),
  setLocation: (latitude: number, longitude: number) => api<void>("/me/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => api<void>("/me/location", { method: "DELETE" }),
  card: (userId: string) => api<ProfileCard>(`/profiles/${userId}`)
};

// ---- Photos ----
export type UploadableImage = { uri: string; mimeType: string; name: string; file?: Blob };

function photoForm(image: UploadableImage): FormData {
  const form = new FormData();
  if (image.file) {
    form.append("photo", image.file, image.name); // web
  } else {
    // React Native's FormData accepts { uri, name, type } descriptors.
    form.append("photo", { uri: image.uri, name: image.name, type: image.mimeType } as unknown as Blob);
  }
  return form;
}

export const photosApi = {
  list: () => api<{ photos: Photo[] }>("/me/photos").then((r) => r.photos),
  upload: (image: UploadableImage) =>
    api<{ photos: Photo[] }>("/me/photos", { method: "POST", form: photoForm(image), timeoutMs: 60_000 }).then((r) => r.photos),
  replace: (photoId: string, image: UploadableImage) =>
    api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "PUT", form: photoForm(image), timeoutMs: 60_000 }).then((r) => r.photos),
  remove: (photoId: string) => api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" }).then((r) => r.photos),
  reorder: (photoIds: string[]) => api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } }).then((r) => r.photos)
};

// ---- Discovery & matching ----
export const discoveryApi = {
  deck: (limit = 10) => api<{ profiles: ProfileCard[] }>(`/discover?limit=${limit}`).then((r) => r.profiles),
  swipe: (targetUserId: string, action: SwipeAction) => api<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

// ---- Chat ----
export const chatApi = {
  conversations: (limit = 50, offset = 0) =>
    api<{ conversations: Conversation[] }>(`/conversations?limit=${limit}&offset=${offset}`).then((r) => r.conversations),
  messages: (conversationId: string, before?: string, limit = 30) =>
    api<MessagePage>(`/conversations/${conversationId}/messages?limit=${limit}${before ? `&before=${encodeURIComponent(before)}` : ""}`),
  send: (conversationId: string, content: string) =>
    api<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { content } }),
  markRead: (conversationId: string) => api<{ lastReadAt: string }>(`/conversations/${conversationId}/read`, { method: "POST" }),
  clear: (conversationId: string) => api<void>(`/conversations/${conversationId}`, { method: "DELETE" })
};

// ---- Notifications ----
export const notificationsApi = {
  list: (limit = 30, offset = 0) =>
    api<{ notifications: AppNotification[]; unreadCount: number }>(`/notifications?limit=${limit}&offset=${offset}`),
  unreadCount: () => api<{ unreadCount: number }>("/notifications/unread-count").then((r) => r.unreadCount),
  markRead: (id: string) => api<AppNotification>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

// ---- Safety ----
export const safetyApi = {
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    api<{ id: string; blocked: boolean }>("/reports", { method: "POST", body: { userId, reason, details } })
};
