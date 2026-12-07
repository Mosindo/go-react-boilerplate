import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";
import { API_URL } from "../config";

export type Tokens = { accessToken: string; refreshToken: string };

const STORAGE_KEY = "lueur.session.v1";
type Listener = (tokens: Tokens | null) => void;

let current: Tokens | null = null;
let refreshing: Promise<string | null> | null = null;
const listeners = new Set<Listener>();

// SecureStore is unavailable on web; the session then lives in memory only
// (no token is ever written to localStorage).
const secureStoreAvailable = Platform.OS !== "web";

export function getTokens(): Tokens | null {
  return current;
}

export function subscribeTokens(listener: Listener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export async function setTokens(tokens: Tokens | null): Promise<void> {
  current = tokens;
  listeners.forEach((l) => l(tokens));
  if (!secureStoreAvailable) {
    return;
  }
  try {
    if (tokens) {
      await SecureStore.setItemAsync(STORAGE_KEY, JSON.stringify(tokens));
    } else {
      await SecureStore.deleteItemAsync(STORAGE_KEY);
    }
  } catch {
    // Keychain/keystore unavailable: the session stays in memory.
  }
}

export async function restoreTokens(): Promise<Tokens | null> {
  if (!secureStoreAvailable) {
    return current;
  }
  try {
    const raw = await SecureStore.getItemAsync(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<Tokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        current = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    current = null;
  }
  return current;
}

/**
 * Exchanges the refresh token for a new pair. Concurrent callers share one
 * in-flight request so the rotating refresh token is only used once.
 * Resolves to null (and clears the session) when the session is dead.
 */
export function refreshAccessToken(fetcher: typeof fetch = fetch): Promise<string | null> {
  if (refreshing) {
    return refreshing;
  }
  const refreshToken = current?.refreshToken;
  if (!refreshToken) {
    return Promise.resolve(null);
  }
  refreshing = (async () => {
    try {
      const res = await fetcher(`${API_URL}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ refreshToken })
      });
      if (res.status === 401 || res.status === 400) {
        await setTokens(null);
        return null;
      }
      if (!res.ok) {
        return null; // transient server issue: keep the session, retry later
      }
      const body = (await res.json()) as { accessToken: string; refreshToken: string };
      await setTokens({ accessToken: body.accessToken, refreshToken: body.refreshToken });
      return body.accessToken;
    } catch {
      return null;
    } finally {
      refreshing = null;
    }
  })();
  return refreshing;
}
