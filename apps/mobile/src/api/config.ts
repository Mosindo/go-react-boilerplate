import { Platform } from "react-native";

function trimSlash(value: string): string {
  return value.replace(/\/+$/, "");
}

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return trimSlash(explicit);
  }
  if (__DEV__) {
    // Emulator defaults. Physical devices must set EXPO_PUBLIC_API_URL to the LAN IP.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

/** Media URLs are returned relative ("/media/...") and signed by the API. */
export function resolveMediaUrl(url: string | null | undefined): string | undefined {
  if (!url) {
    return undefined;
  }
  return /^https?:\/\//.test(url) ? url : `${API_BASE_URL}${url}`;
}

export function realtimeUrl(ticket: string): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}/realtime?ticket=${encodeURIComponent(ticket)}`;
}
