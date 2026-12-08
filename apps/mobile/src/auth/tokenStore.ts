import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type StoredTokens = {
  accessToken: string;
  refreshToken: string;
};

const KEY = "lueur.session.v1";

// Native: OS keychain / keystore. Web: sessionStorage (cleared with the tab),
// never localStorage, to limit exposure of the refresh token.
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
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as Partial<StoredTokens>;
    if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
      return { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
    }
  } catch {
    // Corrupted or unavailable storage: start signed out.
  }
  return null;
}

export async function saveTokens(tokens: StoredTokens): Promise<void> {
  const raw = JSON.stringify(tokens);
  try {
    if (Platform.OS === "web") {
      webStorage()?.setItem(KEY, raw);
    } else {
      await SecureStore.setItemAsync(KEY, raw);
    }
  } catch {
    // Session still works in memory for this run.
  }
}

export async function clearTokens(): Promise<void> {
  try {
    if (Platform.OS === "web") {
      webStorage()?.removeItem(KEY);
    } else {
      await SecureStore.deleteItemAsync(KEY);
    }
  } catch {
    // Nothing to clean.
  }
}
