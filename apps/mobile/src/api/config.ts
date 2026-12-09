import { Platform } from "react-native";

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Emulator defaults; physical devices must set EXPO_PUBLIC_API_URL to the LAN IP.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

/** Media URLs returned by the API are relative and already signed. */
export function mediaUrl(path: string | null | undefined): string | null {
  if (!path) {
    return null;
  }
  return /^https?:\/\//.test(path) ? path : `${API_BASE_URL}${path}`;
}

export function realtimeUrl(): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}/realtime`;
}
