import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

type Listener = (tokens: AuthTokens | null) => void;

const TOKENS_KEY = "lueur.auth.tokens";
let memoryTokens: AuthTokens | null = null;
const listeners = new Set<Listener>();

// SecureStore is unavailable on web; the web build keeps the session in memory only,
// which avoids persisting refresh tokens in localStorage.
const secureStoreAvailable = Platform.OS !== "web";

function emit() {
  listeners.forEach((listener) => listener(memoryTokens));
}

export function subscribeTokens(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function peekTokens(): AuthTokens | null {
  return memoryTokens;
}

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  memoryTokens = tokens;
  emit();
  if (!secureStoreAvailable) {
    return;
  }
  try {
    await SecureStore.setItemAsync(TOKENS_KEY, JSON.stringify(tokens));
  } catch {
    // The in-memory session keeps working when secure storage fails.
  }
}

export async function restoreTokens(): Promise<AuthTokens | null> {
  if (!secureStoreAvailable) {
    return memoryTokens;
  }
  try {
    const serialized = await SecureStore.getItemAsync(TOKENS_KEY);
    if (serialized) {
      const parsed = JSON.parse(serialized) as Partial<AuthTokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        memoryTokens = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    memoryTokens = null;
  }
  return memoryTokens;
}

export async function clearTokens(): Promise<void> {
  memoryTokens = null;
  emit();
  if (!secureStoreAvailable) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Nothing else to clean up.
  }
}
