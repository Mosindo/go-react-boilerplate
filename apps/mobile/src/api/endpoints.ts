import { Platform } from "react-native";
import { api } from "./client";
import type {
  AppNotification,
  AuthSession,
  BlockedUser,
  Interest,
  Match,
  Me,
  Message,
  MessagesPage,
  Page,
  Photo,
  Preferences,
  PublicProfile,
  ReceivedLike,
  ReportReason,
  SwipeDirection,
  SwipeResult
} from "./types";

// ---- Auth -----------------------------------------------------------------

export const authApi = {
  register: (email: string, password: string) =>
    api<AuthSession>("/auth/register", { method: "POST", body: { email, password }, auth: false }),
  login: (email: string, password: string) =>
    api<AuthSession>("/auth/login", { method: "POST", body: { email, password }, auth: false }),
  logout: (refreshToken: string) => api<void>("/auth/logout", { method: "POST", body: { refreshToken }, auth: false }),
  forgotPassword: (email: string) =>
    api<void>("/auth/password/forgot", { method: "POST", body: { email }, auth: false }),
  resetPassword: (email: string, code: string, newPassword: string) =>
    api<void>("/auth/password/reset", { method: "POST", body: { email, code, newPassword }, auth: false }),
  deleteAccount: (password: string) => api<void>("/me", { method: "DELETE", body: { password } })
};

// ---- Profile --------------------------------------------------------------

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: string;
  bio: string;
  interests: string[];
};

export const profileApi = {
  me: () => api<Me>("/me"),
  interests: () => api<{ interests: Interest[] }>("/interests", { auth: false }).then((r) => r.interests),
  updateProfile: (input: ProfileInput) => api<Me>("/me/profile", { method: "PUT", body: input }),
  updatePreferences: (input: Preferences) => api<Me>("/me/preferences", { method: "PUT", body: input }),
  updateLocation: (latitude: number, longitude: number, city: string) =>
    api<Me>("/me/location", { method: "PUT", body: { latitude, longitude, city } }),
  updatePrivacy: (isDiscoverable: boolean, showDistance: boolean) =>
    api<Me>("/me/privacy", { method: "PUT", body: { isDiscoverable, showDistance } }),
  view: (userId: string) => api<PublicProfile>(`/profiles/${userId}`)
};

// ---- Photos ---------------------------------------------------------------

export type LocalImage = { uri: string; mimeType: string };

async function photoForm(image: LocalImage): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts file descriptors of this shape.
    form.append("photo", { uri: image.uri, name: "photo.jpg", type: image.mimeType } as unknown as Blob);
  }
  return form;
}

export const photosApi = {
  upload: async (image: LocalImage) =>
    (await api<{ photos: Photo[] }>("/me/photos", { method: "POST", form: await photoForm(image), timeoutMs: 60_000 }))
      .photos,
  replace: async (photoId: string, image: LocalImage) =>
    (
      await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, {
        method: "PUT",
        form: await photoForm(image),
        timeoutMs: 60_000
      })
    ).photos,
  remove: async (photoId: string) =>
    (await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" })).photos,
  reorder: async (photoIds: string[]) =>
    (await api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } })).photos
};

// ---- Discovery ------------------------------------------------------------

export const discoveryApi = {
  feed: (exclude: string[], limit = 10) => {
    const params = new URLSearchParams({ limit: String(limit) });
    if (exclude.length > 0) {
      params.set("exclude", exclude.slice(-50).join(","));
    }
    return api<{ profiles: PublicProfile[] }>(`/discover?${params.toString()}`).then((r) => r.profiles);
  },
  swipe: (targetId: string, direction: SwipeDirection) =>
    api<SwipeResult>("/swipes", { method: "POST", body: { targetId, direction } }),
  likes: async (before?: string): Promise<Page<ReceivedLike>> => {
    const params = new URLSearchParams({ limit: "20" });
    if (before) {
      params.set("before", before);
    }
    const r = await api<{ likes: ReceivedLike[]; nextCursor: string | null }>(`/likes?${params.toString()}`);
    return { items: r.likes, nextCursor: r.nextCursor };
  }
};

// ---- Matches & chat -------------------------------------------------------

export const matchesApi = {
  list: async (before?: string): Promise<Page<Match>> => {
    const params = new URLSearchParams({ limit: "20" });
    if (before) {
      params.set("before", before);
    }
    const r = await api<{ matches: Match[]; nextCursor: string | null }>(`/matches?${params.toString()}`);
    return { items: r.matches, nextCursor: r.nextCursor };
  },
  get: (matchId: string) => api<Match>(`/matches/${matchId}`),
  unreadCount: () => api<{ count: number }>("/matches/unread-count").then((r) => r.count),
  messages: (matchId: string, before?: string) => {
    const params = new URLSearchParams({ limit: "30" });
    if (before) {
      params.set("before", before);
    }
    return api<MessagesPage>(`/matches/${matchId}/messages?${params.toString()}`);
  },
  send: (matchId: string, body: string) =>
    api<Message>(`/matches/${matchId}/messages`, { method: "POST", body: { body } }),
  markRead: (matchId: string) => api<{ readAt: string }>(`/matches/${matchId}/read`, { method: "POST" }),
  unmatch: (matchId: string) => api<void>(`/matches/${matchId}`, { method: "DELETE" })
};

// ---- Notifications --------------------------------------------------------

export const notificationsApi = {
  list: async (before?: string): Promise<Page<AppNotification>> => {
    const params = new URLSearchParams({ limit: "20" });
    if (before) {
      params.set("before", before);
    }
    const r = await api<{ notifications: AppNotification[]; nextCursor: string | null }>(
      `/notifications?${params.toString()}`
    );
    return { items: r.notifications, nextCursor: r.nextCursor };
  },
  unreadCount: () => api<{ count: number }>("/notifications/unread-count").then((r) => r.count),
  markRead: (id: string) => api<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => api<void>("/notifications/read-all", { method: "POST" })
};

// ---- Safety ---------------------------------------------------------------

export const safetyApi = {
  blocks: () => api<{ blocks: BlockedUser[] }>("/blocks").then((r) => r.blocks),
  block: (userId: string) => api<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => api<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    api<void>("/reports", { method: "POST", body: { userId, reason, details } })
};
