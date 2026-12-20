import { Platform } from "react-native";
import { ApiError, apiRequest } from "./client";
import type { Interest, OwnProfile, Photo, Preferences, ProfileInput } from "./types";

export async function fetchOwnProfile(): Promise<OwnProfile | null> {
  try {
    return await apiRequest<OwnProfile>("/profile");
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      return null;
    }
    throw error;
  }
}

export function saveProfile(input: ProfileInput): Promise<OwnProfile> {
  return apiRequest<OwnProfile>("/profile", { method: "PUT", body: input });
}

export function setVisibility(isVisible: boolean): Promise<OwnProfile> {
  return apiRequest<OwnProfile>("/profile/visibility", { method: "PUT", body: { isVisible } });
}

/** Coordinates are rounded to ~1 km before leaving the device; the server rounds again. */
export function updateLocation(latitude: number, longitude: number): Promise<void> {
  const round = (value: number) => Math.round(value * 100) / 100;
  return apiRequest("/profile/location", {
    method: "PUT",
    body: { latitude: round(latitude), longitude: round(longitude) }
  });
}

export function clearLocation(): Promise<void> {
  return apiRequest("/profile/location", { method: "DELETE" });
}

export async function fetchInterests(): Promise<Interest[]> {
  const response = await apiRequest<{ interests: Interest[] }>("/interests");
  return response.interests;
}

export function fetchPreferences(): Promise<Preferences> {
  return apiRequest<Preferences>("/preferences");
}

export function savePreferences(preferences: Preferences): Promise<Preferences> {
  return apiRequest<Preferences>("/preferences", { method: "PUT", body: preferences });
}

export type LocalImage = { uri: string; mimeType: string; fileName: string };

async function toFormData(image: LocalImage): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, image.fileName);
  } else {
    // React Native's FormData accepts { uri, name, type } file descriptors.
    form.append("photo", { uri: image.uri, name: image.fileName, type: image.mimeType } as unknown as Blob);
  }
  return form;
}

export async function uploadPhoto(image: LocalImage): Promise<Photo> {
  return apiRequest<Photo>("/profile/photos", { method: "POST", body: await toFormData(image) });
}

export async function replacePhoto(photoId: string, image: LocalImage): Promise<Photo> {
  return apiRequest<Photo>(`/profile/photos/${encodeURIComponent(photoId)}`, {
    method: "PUT",
    body: await toFormData(image)
  });
}

export function deletePhoto(photoId: string): Promise<void> {
  return apiRequest(`/profile/photos/${encodeURIComponent(photoId)}`, { method: "DELETE" });
}

export async function reorderPhotos(photoIds: string[]): Promise<Photo[]> {
  const response = await apiRequest<{ photos: Photo[] }>("/profile/photos/order", {
    method: "PUT",
    body: { photoIds }
  });
  return response.photos;
}
