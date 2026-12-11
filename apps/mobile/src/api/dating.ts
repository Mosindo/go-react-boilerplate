import { Platform } from "react-native";
import { apiRequest } from "./client";
import type {
  BlockedUser,
  ConversationsPage,
  Interest,
  Message,
  MessagesPage,
  MyProfile,
  NotificationsPage,
  Photo,
  Preferences,
  ProfileInput,
  PublicProfile,
  ReportReason,
  SwipeAction,
  SwipeResult
} from "./types";

type PhotosResponse = { photos: Photo[] };

export type UploadableImage = { uri: string; mimeType: string; name: string };

async function photoForm(image: UploadableImage): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, image.name);
  } else {
    // React Native's FormData accepts a { uri, name, type } file descriptor.
    form.append("photo", { uri: image.uri, name: image.name, type: image.mimeType } as unknown as Blob);
  }
  return form;
}

export const profileApi = {
  mine: () => apiRequest<MyProfile>("/me/profile"),
  save: (input: ProfileInput) => apiRequest<MyProfile>("/me/profile", { method: "PUT", body: input }),
  savePreferences: (prefs: Preferences) => apiRequest<Preferences>("/me/preferences", { method: "PUT", body: prefs }),
  saveLocation: (latitude: number, longitude: number, city?: string) =>
    apiRequest<void>("/me/location", { method: "PUT", body: { latitude, longitude, city } }),
  interests: () => apiRequest<{ interests: Interest[] }>("/interests"),
  publicProfile: (userId: string) => apiRequest<PublicProfile>(`/profiles/${userId}`)
};

export const photosApi = {
  upload: async (image: UploadableImage) =>
    apiRequest<PhotosResponse>("/me/photos", { method: "POST", form: await photoForm(image), timeoutMs: 60_000 }),
  replace: async (photoId: string, image: UploadableImage) =>
    apiRequest<PhotosResponse>(`/me/photos/${photoId}`, { method: "PUT", form: await photoForm(image), timeoutMs: 60_000 }),
  remove: (photoId: string) => apiRequest<PhotosResponse>(`/me/photos/${photoId}`, { method: "DELETE" }),
  reorder: (photoIds: string[]) => apiRequest<PhotosResponse>("/me/photos/order", { method: "PUT", body: { photoIds } })
};

export const discoveryApi = {
  feed: (exclude: string[], limit = 10) => {
    const params = new URLSearchParams({ limit: String(limit) });
    if (exclude.length > 0) {
      params.set("exclude", exclude.slice(0, 100).join(","));
    }
    return apiRequest<{ profiles: PublicProfile[] }>(`/discovery?${params.toString()}`);
  },
  swipe: (targetUserId: string, action: SwipeAction) =>
    apiRequest<SwipeResult>("/swipes", { method: "POST", body: { targetUserId, action } }),
  unmatch: (matchId: string) => apiRequest<void>(`/matches/${matchId}`, { method: "DELETE" })
};

export const chatApi = {
  conversations: (offset = 0) => apiRequest<ConversationsPage>(`/conversations?limit=30&offset=${offset}`),
  messages: (matchId: string, before?: string) =>
    apiRequest<MessagesPage>(`/conversations/${matchId}/messages?limit=30${before ? `&before=${before}` : ""}`),
  send: (matchId: string, body: string) =>
    apiRequest<Message>(`/conversations/${matchId}/messages`, { method: "POST", body: { body } }),
  markRead: (matchId: string) => apiRequest<void>(`/conversations/${matchId}/read`, { method: "POST" })
};

export const safetyApi = {
  blocks: () => apiRequest<{ blocks: BlockedUser[] }>("/blocks"),
  block: (userId: string) => apiRequest<void>("/blocks", { method: "POST", body: { userId } }),
  unblock: (userId: string) => apiRequest<void>(`/blocks/${userId}`, { method: "DELETE" }),
  report: (userId: string, reason: ReportReason, details: string) =>
    apiRequest<void>("/reports", { method: "POST", body: { userId, reason, details } })
};

export const notificationsApi = {
  list: (offset = 0) => apiRequest<NotificationsPage>(`/notifications?limit=20&offset=${offset}`),
  markRead: (id: string) => apiRequest<void>(`/notifications/${id}/read`, { method: "POST" }),
  markAllRead: () => apiRequest<void>("/notifications/read-all", { method: "POST" })
};
