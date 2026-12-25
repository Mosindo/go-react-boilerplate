import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";
import { API_BASE_URL } from "../config";
import type { AuthResponse } from "./types";

export type Tokens = {
  accessToken: string;
  refreshToken: string;
};

type Listener = (tokens: Tokens | null) => void;

const STORAGE_KEY = "meetsme.session.v1";
const REFRESH_MARGIN_MS = 30_000;
const REFRESH_TIMEOUT_MS = 20_000;

let tokens: Tokens | null = null;
let refreshing: Promise<Tokens | null> | null = null;
const listeners = new Set<Listener>();

// SecureStore is unavailable on web: the session then lives in memory only,
// which is the safest choice for a browser (no token in localStorage).
const persistent = Platform.OS !== "web";

async function persist(value: Tokens | null): Promise<void> {
  if (!persistent) {
    return;
  }
  try {
    if (value) {
      await SecureStore.setItemAsync(STORAGE_KEY, JSON.stringify(value));
    } else {
      await SecureStore.deleteItemAsync(STORAGE_KEY);
    }
  } catch {
    // Keep the in-memory session if secure storage fails.
  }
}

export async function loadSession(): Promise<Tokens | null> {
  if (!persistent) {
    return tokens;
  }
  try {
    const raw = await SecureStore.getItemAsync(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<Tokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        tokens = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    tokens = null;
  }
  return tokens;
}

export function getTokens(): Tokens | null {
  return tokens;
}

export async function setSession(next: Tokens | null): Promise<void> {
  tokens = next;
  await persist(next);
  listeners.forEach((listener) => listener(next));
}

export function onSessionChange(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function decodeBase64Url(segment: string): string {
  const base64 = segment.replace(/-/g, "+").replace(/_/g, "/");
  const padded = base64 + "=".repeat((4 - (base64.length % 4)) % 4);
  return globalThis.atob(padded);
}

/** Returns the access token expiry in ms, or 0 when it cannot be read. */
export function tokenExpiry(accessToken: string): number {
  try {
    const payload = JSON.parse(decodeBase64Url(accessToken.split(".")[1] ?? "")) as { exp?: number };
    return typeof payload.exp === "number" ? payload.exp * 1000 : 0;
  } catch {
    return 0;
  }
}

/**
 * Rotates the refresh token. Concurrent callers share one request. The session
 * ends only when the server rejects the token: a network or server failure
 * resolves to null and keeps it for a later attempt.
 */
export function refreshTokens(): Promise<Tokens | null> {
  if (refreshing) {
    return refreshing;
  }
  const current = tokens;
  if (!current) {
    return Promise.resolve(null);
  }
  refreshing = (async () => {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), REFRESH_TIMEOUT_MS);
    try {
      const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ refreshToken: current.refreshToken }),
        signal: controller.signal
      });
      if (tokens !== current) {
        return null; // Signed out or switched account meanwhile: never revive the old session.
      }
      if (!response.ok) {
        if (response.status === 401 || response.status === 400) {
          await setSession(null);
        }
        return null;
      }
      const data = (await response.json()) as AuthResponse;
      if (tokens !== current) {
        return null;
      }
      const next = { accessToken: data.accessToken, refreshToken: data.refreshToken };
      await setSession(next);
      return next;
    } catch {
      // Network error: keep the session, the next request will retry.
      return null;
    } finally {
      clearTimeout(timeout);
      refreshing = null;
    }
  })();
  return refreshing;
}

/** Returns a non-expired access token, refreshing it proactively. */
export async function getValidAccessToken(): Promise<string | null> {
  if (!tokens) {
    return null;
  }
  const expiry = tokenExpiry(tokens.accessToken);
  if (expiry && expiry - Date.now() < REFRESH_MARGIN_MS) {
    const next = await refreshTokens();
    return next?.accessToken ?? tokens?.accessToken ?? null;
  }
  return tokens.accessToken;
}
