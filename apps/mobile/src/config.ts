import { Platform } from "react-native";

function normalizeBaseUrl(value: string): string {
  return value.replace(/\/+$/, "");
}

/**
 * Resolves the API base URL.
 * - EXPO_PUBLIC_API_URL always wins (required for physical devices: use the LAN IP).
 * - In development, emulators/simulators fall back to the Docker host port.
 */
function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return normalizeBaseUrl(explicit);
  }
  if (__DEV__) {
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

export const WS_URL = API_BASE_URL ? `${API_BASE_URL.replace(/^http/, "ws")}/ws` : "";

export function absoluteUrl(path: string): string {
  if (/^https?:\/\//.test(path)) {
    return path;
  }
  return `${API_BASE_URL}${path}`;
}

/** Expo project that delivers phone notifications. Without it, the app simply does not offer them. */
export const EAS_PROJECT_ID = process.env.EXPO_PUBLIC_EAS_PROJECT_ID?.trim() ?? "";
