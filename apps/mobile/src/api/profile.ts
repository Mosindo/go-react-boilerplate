import { apiRequest } from "./client";
import type { Interest, OwnProfile, Photo, Preferences, PrivacySettings, ProfileCard, ProfilePatch } from "./types";

export type UploadableImage = { uri: string; mimeType: string; fileName: string; webFile?: Blob };

function imageForm(image: UploadableImage): FormData {
  const form = new FormData();
  if (image.webFile) {
    form.append("photo", image.webFile, image.fileName);
  } else {
    // React Native's FormData accepts { uri, name, type } file descriptors.
    form.append("photo", { uri: image.uri, name: image.fileName, type: image.mimeType } as unknown as Blob);
  }
  return form;
}

export const profileApi = {
  me: () => apiRequest<OwnProfile>("/profile/me"),
  update: (patch: ProfilePatch) => apiRequest<OwnProfile>("/profile/me", { method: "PATCH", body: patch }),
  setLocation: (latitude: number, longitude: number, city?: string) =>
    apiRequest<OwnProfile>("/profile/me/location", { method: "PUT", body: { latitude, longitude, city } }),
  clearLocation: () => apiRequest<OwnProfile>("/profile/me/location", { method: "DELETE" }),
  updatePreferences: (prefs: Preferences) =>
    apiRequest<OwnProfile>("/profile/me/preferences", { method: "PUT", body: prefs }),
  updateSettings: (settings: PrivacySettings) =>
    apiRequest<OwnProfile>("/profile/me/settings", { method: "PUT", body: settings }),
  interests: async () => (await apiRequest<{ interests: Interest[] }>("/interests")).interests,
  publicProfile: (userId: string) => apiRequest<ProfileCard>(`/profiles/${userId}`),

  uploadPhoto: async (image: UploadableImage) =>
    (
      await apiRequest<{ photos: Photo[] }>("/profile/me/photos", {
        method: "POST",
        form: imageForm(image),
        timeoutMs: 60_000
      })
    ).photos,
  replacePhoto: async (photoId: string, image: UploadableImage) =>
    (
      await apiRequest<{ photos: Photo[] }>(`/profile/me/photos/${photoId}`, {
        method: "PUT",
        form: imageForm(image),
        timeoutMs: 60_000
      })
    ).photos,
  deletePhoto: async (photoId: string) =>
    (await apiRequest<{ photos: Photo[] }>(`/profile/me/photos/${photoId}`, { method: "DELETE" })).photos,
  reorderPhotos: async (photoIds: string[]) =>
    (await apiRequest<{ photos: Photo[] }>("/profile/me/photos/order", { method: "PUT", body: { photoIds } })).photos
};
