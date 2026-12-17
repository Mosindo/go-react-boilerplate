import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

const TOKENS_KEY = "lueur.auth.tokens";
let memoryTokens: AuthTokens | null = null;
let loaded = false;

// Tokens live in the OS keychain/keystore on native. On web (used for E2E
// tests and previews) they are kept in memory only, never in localStorage.
const secureStoreAvailable = Platform.OS !== "web";

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  memoryTokens = tokens;
  loaded = true;
  if (!secureStoreAvailable) {
    return;
  }
  try {
    await SecureStore.setItemAsync(TOKENS_KEY, JSON.stringify(tokens));
  } catch {
    // Keep the in-memory session if the keychain is unavailable.
  }
}

export async function getTokens(): Promise<AuthTokens | null> {
  if (loaded || !secureStoreAvailable) {
    return memoryTokens;
  }
  try {
    const raw = await SecureStore.getItemAsync(TOKENS_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<AuthTokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        memoryTokens = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    memoryTokens = null;
  }
  loaded = true;
  return memoryTokens;
}

export async function clearTokens(): Promise<void> {
  memoryTokens = null;
  loaded = true;
  if (!secureStoreAvailable) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Ignore cleanup errors.
  }
}
