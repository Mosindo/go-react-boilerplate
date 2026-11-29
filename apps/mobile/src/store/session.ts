import { Platform } from "react-native";
import * as SecureStore from "expo-secure-store";

export type SessionUser = {
  id: string;
  email: string;
  createdAt: string;
};

export type Session = {
  accessToken: string;
  refreshToken: string;
  user: SessionUser;
};

type Listener = () => void;

const STORAGE_KEY = "hearth.session.v1";

let current: Session | null = null;
let hydrated = false;
const listeners = new Set<Listener>();

function emit() {
  listeners.forEach((listener) => listener());
}

// Native builds keep tokens in the OS keychain/keystore. The web target is a
// development/test surface and falls back to localStorage.
async function persist(value: Session | null): Promise<void> {
  const serialized = value ? JSON.stringify(value) : null;
  try {
    if (Platform.OS === "web") {
      if (typeof localStorage === "undefined") return;
      if (serialized) localStorage.setItem(STORAGE_KEY, serialized);
      else localStorage.removeItem(STORAGE_KEY);
      return;
    }
    if (serialized) await SecureStore.setItemAsync(STORAGE_KEY, serialized);
    else await SecureStore.deleteItemAsync(STORAGE_KEY);
  } catch {
    // Storage unavailable: the session still lives in memory.
  }
}

async function read(): Promise<Session | null> {
  try {
    const raw =
      Platform.OS === "web"
        ? typeof localStorage === "undefined"
          ? null
          : localStorage.getItem(STORAGE_KEY)
        : await SecureStore.getItemAsync(STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as Partial<Session>;
    if (parsed.accessToken && parsed.refreshToken && parsed.user?.id) {
      return parsed as Session;
    }
  } catch {
    // Corrupted entry: treat as signed out.
  }
  return null;
}

export const sessionStore = {
  get(): Session | null {
    return current;
  },
  isHydrated(): boolean {
    return hydrated;
  },
  async hydrate(): Promise<Session | null> {
    if (!hydrated) {
      current = await read();
      hydrated = true;
      emit();
    }
    return current;
  },
  async set(session: Session): Promise<void> {
    current = session;
    hydrated = true;
    emit();
    await persist(session);
  },
  async clear(): Promise<void> {
    current = null;
    hydrated = true;
    emit();
    await persist(null);
  },
  subscribe(listener: Listener): () => void {
    listeners.add(listener);
    return () => {
      listeners.delete(listener);
    };
  }
};
