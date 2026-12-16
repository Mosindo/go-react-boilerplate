import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type Tokens = {
  accessToken: string;
  refreshToken: string;
};

const STORAGE_KEY = "meetsme.session.v1";

let current: Tokens | null = null;
const listeners = new Set<(tokens: Tokens | null) => void>();

/**
 * Session tokens live in the OS keychain (expo-secure-store) on iOS/Android.
 * On web there is no secure storage, so the session is kept in memory only.
 */
async function persist(tokens: Tokens | null): Promise<void> {
  if (Platform.OS === "web") {
    return;
  }
  try {
    if (tokens) {
      await SecureStore.setItemAsync(STORAGE_KEY, JSON.stringify(tokens));
    } else {
      await SecureStore.deleteItemAsync(STORAGE_KEY);
    }
  } catch {
    // Secure storage unavailable: the in-memory session still works.
  }
}

export async function restoreSession(): Promise<Tokens | null> {
  if (Platform.OS === "web") {
    return current;
  }
  try {
    const raw = await SecureStore.getItemAsync(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<Tokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        current = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    current = null;
  }
  return current;
}

export function getSession(): Tokens | null {
  return current;
}

export async function setSession(tokens: Tokens | null): Promise<void> {
  current = tokens;
  await persist(tokens);
  listeners.forEach((listener) => listener(tokens));
}

export function onSessionChange(listener: (tokens: Tokens | null) => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
