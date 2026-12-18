import { useSyncExternalStore } from "react";
import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

const TOKENS_KEY = "lueur.auth.tokens";
let current: AuthTokens | null = null;
const listeners = new Set<() => void>();

// Native builds persist tokens in the OS keychain/keystore. On the web,
// tokens stay in memory only (no localStorage) to limit XSS exposure; the
// session ends when the tab is closed.
const canPersist = Platform.OS !== "web";

function emit() {
  listeners.forEach((listener) => listener());
}

export function getTokensSnapshot(): AuthTokens | null {
  return current;
}

export function subscribeTokens(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useTokens(): AuthTokens | null {
  return useSyncExternalStore(subscribeTokens, getTokensSnapshot, getTokensSnapshot);
}

export async function restoreTokens(): Promise<AuthTokens | null> {
  if (!canPersist) {
    return current;
  }
  try {
    const raw = await SecureStore.getItemAsync(TOKENS_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<AuthTokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        current = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
        emit();
      }
    }
  } catch {
    current = null;
  }
  return current;
}

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  current = tokens;
  emit();
  if (!canPersist) {
    return;
  }
  try {
    await SecureStore.setItemAsync(TOKENS_KEY, JSON.stringify(tokens));
  } catch {
    // Keep the in-memory session when secure storage is unavailable.
  }
}

export async function clearTokens(): Promise<void> {
  current = null;
  emit();
  if (!canPersist) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Ignore cleanup errors on unsupported platforms.
  }
}
