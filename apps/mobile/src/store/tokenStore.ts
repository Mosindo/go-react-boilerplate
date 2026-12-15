import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

const TOKENS_KEY = "meetsme.auth.tokens";

// Tokens live in the OS keychain/keystore on native. On web they are kept in
// memory only (no localStorage) to limit XSS exposure: a reload signs out.
let memoryTokens: AuthTokens | null = null;
const secureStoreAvailable = Platform.OS !== "web";

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  memoryTokens = tokens;
  if (!secureStoreAvailable) {
    return;
  }
  try {
    await SecureStore.setItemAsync(TOKENS_KEY, JSON.stringify(tokens));
  } catch {
    // Keep the in-memory session when secure storage is unavailable.
  }
}

export async function getTokens(): Promise<AuthTokens | null> {
  if (memoryTokens || !secureStoreAvailable) {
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
  if (!secureStoreAvailable) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Nothing else to clean.
  }
}
