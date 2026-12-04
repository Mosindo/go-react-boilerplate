import { apiRequest } from "./client";
import type { Interest, MyProfile, Photo, Preferences, ProfileInput, PublicProfile } from "./types";

export function fetchMyProfile(): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/profile");
}

export function saveProfile(input: ProfileInput): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/profile", { method: "PUT", body: input });
}

export function savePreferences(prefs: Preferences): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/preferences", { method: "PUT", body: prefs });
}

export function saveLocation(latitude: number, longitude: number, city: string): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/location", { method: "PUT", body: { latitude, longitude, city } });
}

export function savePrivacy(discoverable: boolean, showDistance: boolean): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/privacy", { method: "PUT", body: { discoverable, showDistance } });
}

export async function fetchInterests(): Promise<Interest[]> {
  const res = await apiRequest<{ interests: Interest[] }>("/interests");
  return res.interests;
}

export function fetchPublicProfile(userId: string): Promise<PublicProfile> {
  return apiRequest<PublicProfile>(`/profiles/${encodeURIComponent(userId)}`);
}

type PhotosResponse = { photos: Photo[] };

export async function uploadPhoto(form: FormData, replaceId?: string): Promise<Photo[]> {
  const path = replaceId ? `/me/photos/${encodeURIComponent(replaceId)}` : "/me/photos";
  const res = await apiRequest<PhotosResponse>(path, { method: replaceId ? "PUT" : "POST", form, timeoutMs: 60_000 });
  return res.photos;
}

export async function deletePhoto(photoId: string): Promise<Photo[]> {
  const res = await apiRequest<PhotosResponse>(`/me/photos/${encodeURIComponent(photoId)}`, { method: "DELETE" });
  return res.photos;
}

export async function reorderPhotos(photoIds: string[]): Promise<Photo[]> {
  const res = await apiRequest<PhotosResponse>("/me/photos/order", { method: "PUT", body: { photoIds } });
  return res.photos;
}
