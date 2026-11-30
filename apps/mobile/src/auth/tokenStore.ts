import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

export type StoredTokens = {
  accessToken: string;
  refreshToken: string;
};

const KEY = "lueur.session.v1";
let memory: StoredTokens | null = null;

// Native platforms persist tokens in the OS keychain/keystore. The web build
// keeps them in memory only (no localStorage) to limit XSS exposure: a page
// reload asks the member to sign in again.
const persistent = Platform.OS !== "web";

export function currentTokens(): StoredTokens | null {
  return memory;
}

export async function loadTokens(): Promise<StoredTokens | null> {
  if (!persistent) {
    return memory;
  }
  try {
    const raw = await SecureStore.getItemAsync(KEY);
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

export async function saveTokens(tokens: StoredTokens): Promise<void> {
  memory = tokens;
  if (persistent) {
    try {
      await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
    } catch {
      // Secure storage unavailable: the session stays in memory.
    }
  }
}

export async function clearTokens(): Promise<void> {
  memory = null;
  if (persistent) {
    try {
      await SecureStore.deleteItemAsync(KEY);
    } catch {
      // Nothing to clean.
    }
  }
}
