import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

const TOKENS_KEY = "braise.auth.tokens";

/**
 * Tokens live in the platform keychain/keystore. On the web build they are
 * kept in memory only (never in localStorage) to limit XSS exposure.
 */
const canPersist = Platform.OS !== "web";

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  if (!canPersist) {
    return;
  }
  try {
    await SecureStore.setItemAsync(TOKENS_KEY, JSON.stringify(tokens));
  } catch {
    // Secure storage unavailable: the session simply won't survive a restart.
  }
}

export async function loadTokens(): Promise<AuthTokens | null> {
  if (!canPersist) {
    return null;
  }
  try {
    const raw = await SecureStore.getItemAsync(TOKENS_KEY);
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
  if (!canPersist) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(TOKENS_KEY);
  } catch {
    // Nothing to clean up.
  }
}
