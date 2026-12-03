import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type Tokens = { accessToken: string; refreshToken: string };

const KEY = "lueur.session.v1";
let memory: Tokens | null = null;
const listeners = new Set<(tokens: Tokens | null) => void>();

// Native: tokens live in the OS keychain/keystore. Web builds keep them in
// memory only (no localStorage), so a reload requires signing in again.
const persistent = Platform.OS !== "web";

export function currentTokens(): Tokens | null {
  return memory;
}

export function onTokensChange(listener: (tokens: Tokens | null) => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function emit() {
  listeners.forEach((l) => l(memory));
}

export async function loadTokens(): Promise<Tokens | null> {
  if (!persistent) {
    return memory;
  }
  try {
    const raw = await SecureStore.getItemAsync(KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<Tokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        memory = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    memory = null;
  }
  return memory;
}

export async function saveTokens(tokens: Tokens): Promise<void> {
  memory = tokens;
  emit();
  if (persistent) {
    try {
      await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
    } catch {
      // Keep the in-memory session if secure storage is unavailable.
    }
  }
}

export async function clearTokens(): Promise<void> {
  memory = null;
  emit();
  if (persistent) {
    try {
      await SecureStore.deleteItemAsync(KEY);
    } catch {
      // Nothing else to clean.
    }
  }
}
