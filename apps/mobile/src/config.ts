import { Platform } from "react-native";

function normalizeBaseUrl(value: string): string {
  return value.replace(/\/+$/, "");
}

/**
 * Resolves the API base URL. EXPO_PUBLIC_API_URL always wins; in development
 * we fall back to the default Docker port (Android emulators reach the host
 * through 10.0.2.2). Physical phones must use the machine's LAN IP.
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

export const APP_NAME = "Accord";
