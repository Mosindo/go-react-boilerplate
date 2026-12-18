import { apiRequest, imageFormData } from "./client";
import type { Interest, MyProfile, Photo, Preferences, ProfileCard, UpsertProfileInput } from "./types";

export function getMyProfile(): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/profile");
}

export function saveProfile(input: UpsertProfileInput): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/profile", { method: "PUT", body: input });
}

export function savePreferences(input: Preferences): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/preferences", { method: "PUT", body: input });
}

export function savePrivacy(input: { isVisible: boolean; showDistance: boolean }): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/privacy", { method: "PUT", body: input });
}

export function saveLocation(input: { latitude: number; longitude: number; city?: string }): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/location", { method: "PUT", body: input });
}

export function clearLocation(): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/location", { method: "DELETE" });
}

export async function listInterests(): Promise<Interest[]> {
  const res = await apiRequest<{ interests: Interest[] }>("/interests");
  return res.interests;
}

export function getProfileCard(userId: string): Promise<ProfileCard> {
  return apiRequest<ProfileCard>(`/profiles/${userId}`);
}

export async function uploadPhoto(uri: string): Promise<Photo> {
  return apiRequest<Photo>("/me/photos", { method: "POST", form: await imageFormData(uri) });
}

export async function replacePhoto(photoId: string, uri: string): Promise<Photo> {
  return apiRequest<Photo>(`/me/photos/${photoId}`, { method: "PUT", form: await imageFormData(uri) });
}

export async function deletePhoto(photoId: string): Promise<Photo[]> {
  const res = await apiRequest<{ photos: Photo[] }>(`/me/photos/${photoId}`, { method: "DELETE" });
  return res.photos;
}

export async function reorderPhotos(photoIds: string[]): Promise<Photo[]> {
  const res = await apiRequest<{ photos: Photo[] }>("/me/photos/order", { method: "PUT", body: { photoIds } });
  return res.photos;
}
