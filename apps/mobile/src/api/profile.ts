import { Platform } from "react-native";
import { api } from "./client";
import type { Interest, MyProfile, Photo, Preferences, ProfileCard, ProfileUpdate } from "./types";

export type LocalImage = {
  uri: string;
  mimeType?: string | null;
};

async function photoForm(image: LocalImage): Promise<FormData> {
  const form = new FormData();
  const type = image.mimeType ?? "image/jpeg";
  if (Platform.OS === "web") {
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts a file descriptor object.
    form.append("photo", { uri: image.uri, name: "photo.jpg", type } as unknown as Blob);
  }
  return form;
}

export const profileApi = {
  getMine: () => api<MyProfile>("/me/profile"),
  update: (update: ProfileUpdate) => api<MyProfile>("/me/profile", { method: "PUT", body: update }),
  updatePreferences: (prefs: Preferences) => api<Preferences>("/me/preferences", { method: "PUT", body: prefs }),
  interestsCatalog: () => api<{ interests: Interest[] }>("/interests").then((r) => r.interests),
  setInterests: (interestIds: number[]) =>
    api<{ interests: Interest[] }>("/me/interests", { method: "PUT", body: { interestIds } }).then((r) => r.interests),
  updateLocation: (latitude: number, longitude: number) => api<void>("/me/location", { method: "PUT", body: { latitude, longitude } }),
  clearLocation: () => api<void>("/me/location", { method: "DELETE" }),
  updatePrivacy: (isVisible: boolean, showDistance: boolean) =>
    api<void>("/me/privacy", { method: "PUT", body: { isVisible, showDistance } }),
  card: (userId: string) => api<ProfileCard>(`/profiles/${userId}`),

  uploadPhoto: async (image: LocalImage) =>
    (await api<{ photos: Photo[] }>("/me/photos", { method: "POST", form: await photoForm(image), timeoutMs: 60_000 })).photos,
  replacePhoto: async (photoId: string, image: LocalImage) =>
    (
      await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, {
        method: "PUT",
        form: await photoForm(image),
        timeoutMs: 60_000
      })
    ).photos,
  deletePhoto: (photoId: string) => api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" }).then((r) => r.photos),
  reorderPhotos: (photoIds: string[]) =>
    api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } }).then((r) => r.photos)
};
