import * as SecureStore from "expo-secure-store";
import { Platform } from "react-native";

export type AuthTokens = {
  accessToken: string;
  refreshToken: string;
};

type Listener = (tokens: AuthTokens | null) => void;

const TOKENS_KEY = "lueur.auth.tokens";
let memoryTokens: AuthTokens | null = null;
let loaded = false;
const listeners = new Set<Listener>();

// Native builds keep tokens in the OS keychain/keystore. The web build (used for development and
// browser E2E tests) keeps them in sessionStorage so they never outlive the tab.
const webStorage = (): Storage | null => {
  if (Platform.OS !== "web" || typeof window === "undefined") {
    return null;
  }
  try {
    return window.sessionStorage;
  } catch {
    return null;
  }
};

async function persist(value: string | null): Promise<void> {
  const web = webStorage();
  try {
    if (web) {
      if (value === null) {
        web.removeItem(TOKENS_KEY);
      } else {
        web.setItem(TOKENS_KEY, value);
      }
      return;
    }
    if (value === null) {
      await SecureStore.deleteItemAsync(TOKENS_KEY);
    } else {
      await SecureStore.setItemAsync(TOKENS_KEY, value);
    }
  } catch {
    // Secure storage unavailable: the session simply lives in memory.
  }
}

async function readPersisted(): Promise<string | null> {
  const web = webStorage();
  try {
    if (web) {
      return web.getItem(TOKENS_KEY);
    }
    return await SecureStore.getItemAsync(TOKENS_KEY);
  } catch {
    return null;
  }
}

function emit() {
  listeners.forEach((listener) => listener(memoryTokens));
}

export async function loadTokens(): Promise<AuthTokens | null> {
  if (loaded) {
    return memoryTokens;
  }
  const raw = await readPersisted();
  loaded = true;
  if (raw) {
    try {
      const parsed = JSON.parse(raw) as Partial<AuthTokens>;
      if (typeof parsed.accessToken === "string" && typeof parsed.refreshToken === "string") {
        memoryTokens = { accessToken: parsed.accessToken, refreshToken: parsed.refreshToken };
      }
    } catch {
      memoryTokens = null;
    }
  }
  return memoryTokens;
}

export function getTokens(): AuthTokens | null {
  return memoryTokens;
}

export async function saveTokens(tokens: AuthTokens): Promise<void> {
  memoryTokens = tokens;
  loaded = true;
  emit();
  await persist(JSON.stringify(tokens));
}

export async function clearTokens(): Promise<void> {
  memoryTokens = null;
  loaded = true;
  emit();
  await persist(null);
}

export function subscribeTokens(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
