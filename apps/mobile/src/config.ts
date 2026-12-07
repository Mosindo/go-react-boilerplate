import { Platform } from "react-native";

function normalize(url: string): string {
  return url.trim().replace(/\/+$/, "");
}

/**
 * Resolves the API base URL. EXPO_PUBLIC_* values are bundled into the app:
 * they are public by design and must never contain secrets.
 */
function resolveApiUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL;
  if (explicit && explicit.trim()) {
    return normalize(explicit);
  }
  if (__DEV__) {
    // Android emulators reach the host machine through 10.0.2.2.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_URL = resolveApiUrl();

export const WS_URL = API_URL.replace(/^http/, "ws") + "/ws";

export const APP_NAME = "Lueur";
