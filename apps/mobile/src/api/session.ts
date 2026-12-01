import * as SecureStore from "expo-secure-store";

export type Session = {
  accessToken: string;
  refreshToken: string;
};

type Listener = (session: Session | null) => void;

const STORAGE_KEY = "accord.session.v1";
let current: Session | null = null;
const listeners = new Set<Listener>();

/**
 * Tokens live in the OS keychain/keystore via SecureStore. On web (used for
 * end-to-end tests) SecureStore is unavailable and the session stays in
 * memory only, which is the safer default for browsers.
 */
export async function loadSession(): Promise<Session | null> {
  try {
    const raw = await SecureStore.getItemAsync(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<Session>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        current = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    }
  } catch {
    // Secure storage unavailable (web): keep the in-memory session.
  }
  return current;
}

export function getSession(): Session | null {
  return current;
}

export async function setSession(session: Session | null): Promise<void> {
  current = session;
  try {
    if (session) {
      await SecureStore.setItemAsync(STORAGE_KEY, JSON.stringify(session));
    } else {
      await SecureStore.deleteItemAsync(STORAGE_KEY);
    }
  } catch {
    // Ignore: in-memory session still applies.
  }
  listeners.forEach((listener) => listener(session));
}

export function subscribeSession(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
