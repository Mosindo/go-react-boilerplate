import { apiRequest, jsonBody } from "./client";
import type { Interest, MyProfile, Preferences, Privacy, ProfileInput, PublicProfile } from "./types";

export async function listInterests(): Promise<Interest[]> {
  const payload = await apiRequest<{ interests: Interest[] }>("/interests");
  return payload.interests;
}

export function fetchMyProfile(): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/profile");
}

export function saveProfile(input: ProfileInput): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/profile", { method: "PUT", body: jsonBody(input) });
}

export function savePreferences(input: Preferences): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/preferences", { method: "PUT", body: jsonBody(input) });
}

export function savePrivacy(input: Privacy): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/privacy", { method: "PUT", body: jsonBody(input) });
}

export function saveLocation(latitude: number, longitude: number): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/location", { method: "PUT", body: jsonBody({ latitude, longitude }) });
}

export function clearLocation(): Promise<MyProfile> {
  return apiRequest<MyProfile>("/me/location", { method: "DELETE" });
}

export function fetchPublicProfile(userId: string): Promise<PublicProfile> {
  return apiRequest<PublicProfile>(`/profiles/${encodeURIComponent(userId)}`);
}
