import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

const TOKENS_KEY = "meetsme.auth.tokens";

function webStorage(): Storage | null {
  if (Platform.OS !== "web" || typeof window === "undefined") {
    return null;
  }
  try {
    // sessionStorage keeps the session for the tab only, limiting exposure on shared computers.
    return window.sessionStorage;
  } catch {
    return null;
  }
}

function parseTokens(serialized: string | null): AuthTokens | null {
  if (!serialized) {
    return null;
  }
  try {
    const parsed = JSON.parse(serialized) as Partial<AuthTokens>;
    if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
      return { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
    }
  } catch {
    // Corrupted payload: treat as signed out.
  }
  return null;
}

export async function persistTokens(tokens: AuthTokens): Promise<void> {
  const serialized = JSON.stringify(tokens);
  const storage = webStorage();
  if (storage) {
    storage.setItem(TOKENS_KEY, serialized);
    return;
  }
  try {
    await SecureStore.setItemAsync(TOKENS_KEY, serialized);
  } catch {
    // Secure storage unavailable: the session stays in memory only.
  }
}

export async function loadTokens(): Promise<AuthTokens | null> {
  const storage = webStorage();
  if (storage) {
    return parseTokens(storage.getItem(TOKENS_KEY));
  }
  try {
    return parseTokens(await SecureStore.getItemAsync(TOKENS_KEY));
  } catch {
    return null;
  }
}

export async function deleteTokens(): Promise<void> {
  const storage = webStorage();
  if (storage) {
    storage.removeItem(TOKENS_KEY);
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Nothing to clean up.
  }
}
