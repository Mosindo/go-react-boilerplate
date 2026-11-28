import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";
import type { AuthUser } from "../api/types";

export type Session = {
  accessToken: string;
  refreshToken: string;
  user: AuthUser;
};

type Listener = (session: Session | null, reason?: "expired") => void;

const STORAGE_KEY = "braise.session.v1";
let current: Session | null = null;
const listeners = new Set<Listener>();

// Refresh tokens are kept in the OS keychain/keystore on devices. The web
// build (used for development and E2E tests) keeps them in memory only, so
// they are never exposed to page scripts through localStorage.
const persistent = Platform.OS !== "web";

export function getSession(): Session | null {
  return current;
}

export function subscribeSession(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function notify(reason?: "expired") {
  listeners.forEach((listener) => listener(current, reason));
}

export async function setSession(next: Session): Promise<void> {
  current = next;
  notify();
  if (persistent) {
    try {
      await SecureStore.setItemAsync(STORAGE_KEY, JSON.stringify(next));
    } catch {
      // Keychain unavailable: the session stays in memory for this run.
    }
  }
}

export async function clearSession(reason?: "expired"): Promise<void> {
  current = null;
  notify(reason);
  if (persistent) {
    try {
      await SecureStore.deleteItemAsync(STORAGE_KEY);
    } catch {
      // Nothing to clean.
    }
  }
}

export async function restoreSession(): Promise<Session | null> {
  if (!persistent) return current;
  try {
    const raw = await SecureStore.getItemAsync(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<Session>;
    if (parsed.accessToken && parsed.refreshToken && parsed.user?.id) {
      current = parsed as Session;
      return current;
    }
  } catch {
    // Corrupted entry: start signed out.
  }
  return null;
}
