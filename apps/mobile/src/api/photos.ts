import { Platform } from "react-native";
import { apiRequest, jsonBody } from "./client";
import type { Photo } from "./types";

export type LocalImage = {
  uri: string;
  mimeType?: string | null;
  fileName?: string | null;
};

async function buildPhotoForm(image: LocalImage): Promise<FormData> {
  const form = new FormData();
  const type = image.mimeType ?? "image/jpeg";
  const name = image.fileName ?? `photo.${type.split("/")[1] ?? "jpg"}`;
  if (Platform.OS === "web") {
    // On web the picker returns blob: or data: URIs; turn them into a real Blob.
    const blob = await (await fetch(image.uri)).blob();
    form.append("photo", blob, name);
  } else {
    // React Native's FormData accepts file descriptors in this shape.
    form.append("photo", { uri: image.uri, name, type } as unknown as Blob);
  }
  return form;
}

export async function uploadPhoto(image: LocalImage): Promise<Photo> {
  return apiRequest<Photo>("/me/photos", { method: "POST", body: await buildPhotoForm(image) });
}

export async function replacePhoto(photoId: string, image: LocalImage): Promise<Photo> {
  return apiRequest<Photo>(`/me/photos/${encodeURIComponent(photoId)}`, {
    method: "PUT",
    body: await buildPhotoForm(image)
  });
}

export function deletePhoto(photoId: string): Promise<void> {
  return apiRequest(`/me/photos/${encodeURIComponent(photoId)}`, { method: "DELETE" });
}

export async function reorderPhotos(photoIds: string[]): Promise<Photo[]> {
  const payload = await apiRequest<{ photos: Photo[] }>("/me/photos/order", {
    method: "PUT",
    body: jsonBody({ photoIds })
  });
  return payload.photos;
}
