import { Platform } from "react-native";
import { api } from "./client";
import type { Interest, MyProfile, Photo, Preferences, ProfileUpdate } from "./types";

export type LocalImage = {
  uri: string;
  mimeType?: string;
  fileName?: string;
};

async function photoForm(image: LocalImage): Promise<FormData> {
  const form = new FormData();
  const name = image.fileName ?? "photo.jpg";
  const type = image.mimeType ?? "image/jpeg";
  if (Platform.OS === "web") {
    // On web the picker returns blob:/data: URIs that must be turned into a Blob.
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, name);
  } else {
    // React Native's FormData accepts file descriptors {uri, name, type}.
    form.append("photo", { uri: image.uri, name, type } as unknown as Blob);
  }
  return form;
}

export const profileApi = {
  me: () => api<MyProfile>("/profile/me"),
  update: (update: ProfileUpdate) => api<MyProfile>("/profile/me", { method: "PATCH", body: update }),
  updatePreferences: (preferences: Preferences) => api<MyProfile>("/profile/me/preferences", { method: "PUT", body: preferences }),
  updateLocation: (latitude: number, longitude: number) => api<MyProfile>("/profile/me/location", { method: "PUT", body: { latitude, longitude } }),
  interests: () => api<{ interests: Interest[] }>("/interests"),
  uploadPhoto: async (image: LocalImage) =>
    api<{ photos: Photo[] }>("/profile/me/photos", { method: "POST", form: await photoForm(image), timeoutMs: 60_000 }),
  replacePhoto: async (photoId: string, image: LocalImage) =>
    api<{ photos: Photo[] }>(`/profile/me/photos/${photoId}`, { method: "PUT", form: await photoForm(image), timeoutMs: 60_000 }),
  deletePhoto: (photoId: string) => api<{ photos: Photo[] }>(`/profile/me/photos/${photoId}`, { method: "DELETE" }),
  reorderPhotos: (photoIds: string[]) => api<{ photos: Photo[] }>("/profile/me/photos/order", { method: "PUT", body: { photoIds } })
};
