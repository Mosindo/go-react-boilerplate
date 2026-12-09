import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

// Token storage: Keychain/Keystore on native. On web, the refresh token is
// kept in sessionStorage (tab-scoped) because SecureStore is unavailable.
const KEY = "lueur.session.v1";

export type StoredTokens = { accessToken: string; refreshToken: string };

let memory: StoredTokens | null = null;
const listeners = new Set<(tokens: StoredTokens | null) => void>();

function webStorage(): Storage | null {
  try {
    return typeof window !== "undefined" ? window.sessionStorage : null;
  } catch {
    return null;
  }
}

export async function loadTokens(): Promise<StoredTokens | null> {
  try {
    const raw = Platform.OS === "web" ? webStorage()?.getItem(KEY) : await SecureStore.getItemAsync(KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<StoredTokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        memory = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    memory = null;
  }
  return memory;
}

export function currentTokens(): StoredTokens | null {
  return memory;
}

export async function setTokens(tokens: StoredTokens | null): Promise<void> {
  memory = tokens;
  listeners.forEach((l) => l(tokens));
  try {
    if (Platform.OS === "web") {
      const storage = webStorage();
      if (tokens) {
        storage?.setItem(KEY, JSON.stringify(tokens));
      } else {
        storage?.removeItem(KEY);
      }
    } else if (tokens) {
      await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
    } else {
      await SecureStore.deleteItemAsync(KEY);
    }
  } catch {
    // Storage failures keep the in-memory session usable.
  }
}

/** Notified when tokens change, including forced sign-out after a failed refresh. */
export function onTokensChange(listener: (tokens: StoredTokens | null) => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
