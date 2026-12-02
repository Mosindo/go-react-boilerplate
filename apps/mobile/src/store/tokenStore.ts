import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type Tokens = { accessToken: string; refreshToken: string };

const KEY = "lueur.session.v1";
let memory: Tokens | null = null;
const listeners = new Set<(tokens: Tokens | null) => void>();

// On native, tokens live in the OS keychain/keystore. On web (used for development and
// end-to-end tests) they stay in memory only: we never put a refresh token in localStorage.
const persistent = Platform.OS !== "web";

export async function loadTokens(): Promise<Tokens | null> {
  if (!persistent) return memory;
  try {
    const raw = await SecureStore.getItemAsync(KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<Tokens>;
    if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
      memory = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
    }
  } catch {
    memory = null;
  }
  return memory;
}

export function currentTokens(): Tokens | null {
  return memory;
}

export async function saveTokens(tokens: Tokens): Promise<void> {
  memory = tokens;
  listeners.forEach((l) => l(tokens));
  if (persistent) {
    try {
      await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
    } catch {
      // Keychain unavailable: the session survives until the app is closed.
    }
  }
}

export async function clearTokens(): Promise<void> {
  memory = null;
  listeners.forEach((l) => l(null));
  if (persistent) {
    try {
      await SecureStore.deleteItemAsync(KEY);
    } catch {
      // Nothing to clean.
    }
  }
}

export function onTokensChange(listener: (tokens: Tokens | null) => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
