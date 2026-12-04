import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

const TOKENS_KEY = "lueur.auth.tokens";

// Native: tokens live in the OS keychain/keystore (expo-secure-store).
// Web: sessionStorage (cleared with the tab) since there is no secure store.
const webStorage = {
  get(): string | null {
    try {
      return globalThis.sessionStorage?.getItem(TOKENS_KEY) ?? null;
    } catch {
      return null;
    }
  },
  set(value: string) {
    try {
      globalThis.sessionStorage?.setItem(TOKENS_KEY, value);
    } catch {
      // Storage unavailable (private mode): the session stays in memory only.
    }
  },
  remove() {
    try {
      globalThis.sessionStorage?.removeItem(TOKENS_KEY);
    } catch {
      // Nothing to clean.
    }
  }
};

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  const serialized = JSON.stringify(tokens);
  if (Platform.OS === "web") {
    webStorage.set(serialized);
    return;
  }
  await SecureStore.setItemAsync(TOKENS_KEY, serialized);
}

export async function loadTokens(): Promise<AuthTokens | null> {
  try {
    const raw = Platform.OS === "web" ? webStorage.get() : await SecureStore.getItemAsync(TOKENS_KEY);
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as Partial<AuthTokens>;
    if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
      return { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
    }
  } catch {
    // Corrupted entry: treat as signed out.
  }
  return null;
}

export async function clearTokens(): Promise<void> {
  if (Platform.OS === "web") {
    webStorage.remove();
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Already removed.
  }
}
