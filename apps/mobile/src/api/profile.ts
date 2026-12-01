import { Platform } from "react-native";
import { api } from "./client";
import type { Interest, MyProfile, Photo, Preferences, ProfileCard, ProfileInput } from "./types";

export function getMyProfile(): Promise<MyProfile> {
  return api<MyProfile>("/me/profile");
}

export function saveProfile(input: ProfileInput): Promise<MyProfile> {
  return api<MyProfile>("/me/profile", { method: "PUT", body: input });
}

export function savePreferences(prefs: Preferences): Promise<Preferences> {
  return api<Preferences>("/me/preferences", { method: "PUT", body: prefs });
}

export function setLocation(latitude: number, longitude: number): Promise<void> {
  return api("/me/location", { method: "PUT", body: { latitude, longitude } });
}

export function clearLocation(): Promise<void> {
  return api("/me/location", { method: "DELETE" });
}

export async function listInterests(): Promise<Interest[]> {
  const res = await api<{ interests: Interest[] }>("/interests");
  return res.interests;
}

export function viewProfile(userId: string): Promise<ProfileCard> {
  return api<ProfileCard>(`/profiles/${userId}`);
}

async function photoForm(uri: string): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts file descriptors with a local uri.
    form.append("photo", { uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return form;
}

export async function uploadPhoto(uri: string): Promise<Photo[]> {
  const res = await api<{ photos: Photo[] }>("/me/photos", {
    method: "POST",
    form: await photoForm(uri),
    timeoutMs: 60_000
  });
  return res.photos;
}

export async function replacePhoto(photoId: string, uri: string): Promise<Photo[]> {
  const res = await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, {
    method: "PUT",
    form: await photoForm(uri),
    timeoutMs: 60_000
  });
  return res.photos;
}

export async function deletePhoto(photoId: string): Promise<Photo[]> {
  const res = await api<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" });
  return res.photos;
}

export async function reorderPhotos(photoIds: string[]): Promise<Photo[]> {
  const res = await api<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } });
  return res.photos;
}
