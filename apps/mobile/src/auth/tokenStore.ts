import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type StoredTokens = { accessToken: string; refreshToken: string };

const KEY = "lueur.session.v1";

// On native, tokens live in the OS keychain/keystore. On web there is no secure
// storage: the session is kept in memory only (never in localStorage).
const canPersist = Platform.OS !== "web";

export async function saveTokens(tokens: StoredTokens): Promise<void> {
  if (!canPersist) {
    return;
  }
  try {
    await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
  } catch {
    // Keep the in-memory session if the keystore is unavailable.
  }
}

export async function loadTokens(): Promise<StoredTokens | null> {
  if (!canPersist) {
    return null;
  }
  try {
    const raw = await SecureStore.getItemAsync(KEY);
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as Partial<StoredTokens>;
    if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
      return { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
    }
  } catch {
    // Corrupted entry: start signed out.
  }
  return null;
}

export async function clearTokens(): Promise<void> {
  if (!canPersist) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(KEY);
  } catch {
    // Nothing else to do.
  }
}
