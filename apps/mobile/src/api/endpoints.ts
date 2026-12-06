import { request } from "./client";
import type {
  AuthSession,
  AuthUser,
  BlockedUser,
  Conversation,
  ConversationsPage,
  Interest,
  Message,
  MessagesPage,
  MyProfileResponse,
  NotificationsPage,
  Photo,
  ProfileCard,
  ProfileInput,
  ReadEvent,
  ReportReason,
  SwipeResult
} from "./types";

export const authApi = {
  register: (email: string, password: string) =>
    request<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    request<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  refresh: (refreshToken: string) =>
    request<AuthSession>("/auth/refresh", { method: "POST", body: { refreshToken }, auth: false }),
  logout: (refreshToken: string) => request<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) => request<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    request<void>("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  me: () => request<AuthUser>("/me"),
  changePassword: (currentPassword: string, newPassword: string) =>
    request<void>("/me/password", { method: "POST", body: { currentPassword, newPassword } }),
  deleteAccount: (password: string) => request<void>("/me", { method: "DELETE", body: { password } })
};

export const profileApi = {
  mine: () => request<MyProfileResponse>("/profile"),
  save: (input: ProfileInput) => request<MyProfileResponse>("/profile", { method: "PUT", body: input }),
  setLocation: (latitude: number, longitude: number) =>
    request<void>("/profile/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => request<void>("/profile/location", { method: "DELETE" }),
  setVisibility: (isVisible: boolean) => request<void>("/profile/visibility", { method: "PUT", body: { isVisible } }),
  interests: () => request<{ interests: Interest[] }>("/interests"),
  view: (userId: string) => request<ProfileCard>(`/profiles/${userId}`)
};

export type UploadFile = { uri: string; name: string; type: string; webBlob?: Blob };

function toForm(file: UploadFile): FormData {
  const form = new FormData();
  if (file.webBlob) {
    form.append("file", file.webBlob, file.name);
  } else {
    // React Native's FormData accepts a { uri, name, type } descriptor.
    form.append("file", { uri: file.uri, name: file.name, type: file.type } as unknown as Blob);
  }
  return form;
}

export const photosApi = {
  list: () => request<{ photos: Photo[] }>("/photos"),
  upload: (file: UploadFile) => request<Photo>("/photos", { method: "POST", form: toForm(file), timeoutMs: 60_000 }),
  replace: (photoId: string, file: UploadFile) =>
    request<Photo>(`/photos/${photoId}`, { method: "PUT", form: toForm(file), timeoutMs: 60_000 }),
  remove: (photoId: string) => request<void>(`/photos/${photoId}`, { method: "DELETE" }),
  reorder: (photoIds: string[]) => request<{ photos: Photo[] }>("/photos/order", { method: "PUT", body: { photoIds } })
};

export const discoveryApi = {
  deck: (limit = 10) => request<{ profiles: ProfileCard[] }>(`/discovery?limit=${limit}`),
  like: (userId: string) => request<SwipeResult>(`/discovery/${userId}/like`, { method: "POST" }),
  pass: (userId: string) => request<SwipeResult>(`/discovery/${userId}/pass`, { method: "POST" }),
  unmatch: (matchId: string) => request<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  list: (offset = 0, limit = 20) => request<ConversationsPage>(`/conversations?limit=${limit}&offset=${offset}`),
  get: (conversationId: string) => request<Conversation>(`/conversations/${conversationId}`),
  messages: (conversationId: string, before?: string, limit = 30) =>
    request<MessagesPage>(
      `/conversations/${conversationId}/messages?limit=${limit}${before ? `&before=${encodeURIComponent(before)}` : ""}`
    ),
  send: (conversationId: string, body: string) =>
    request<Message>(`/conversations/${conversationId}/messages`, { method: "POST", body: { body } }),
  markRead: (conversationId: string) => request<ReadEvent>(`/conversations/${conversationId}/read`, { method: "POST" }),
  hide: (conversationId: string) => request<void>(`/conversations/${conversationId}`, { method: "DELETE" })
};

export const notificationsApi = {
  list: (offset = 0, limit = 20) => request<NotificationsPage>(`/notifications?limit=${limit}&offset=${offset}`),
  markRead: (id: string) => request<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => request<void>("/notifications/read-all", { method: "POST" })
};

export const safetyApi = {
  blocked: () => request<{ blocked: BlockedUser[] }>("/blocks"),
  block: (userId: string) => request<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => request<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    request<{ id: string }>("/reports", { method: "POST", body: { userId, reason, details } })
};
