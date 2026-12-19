import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

export type Tokens = {
  accessToken: string;
  refreshToken: string;
};

const KEY = "lueur.session.v1";
let memory: Tokens | null = null;

// Native platforms persist tokens in the OS keychain/keystore. On the web the
// session stays in memory only: we never put refresh tokens in localStorage.
const persistent = Platform.OS !== "web";

export function currentTokens(): Tokens | null {
  return memory;
}

export async function loadTokens(): Promise<Tokens | null> {
  if (memory || !persistent) {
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
  if (!persistent) {
    return;
  }
  try {
    await SecureStore.setItemAsync(KEY, JSON.stringify(tokens));
  } catch {
    // The in-memory session keeps working if secure storage is unavailable.
  }
}

export async function clearTokens(): Promise<void> {
  memory = null;
  if (!persistent) {
    return;
  }
  try {
    await SecureStore.deleteItemAsync(KEY);
  } catch {
    // Nothing to clean up.
  }
}
