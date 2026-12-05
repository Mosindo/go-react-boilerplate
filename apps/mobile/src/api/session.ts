import { useSyncExternalStore } from "react";
import { clearTokens, loadTokens, saveTokens, type AuthTokens } from "../store/tokenStore";

/**
 * Single source of truth for the auth tokens. The API client reads and
 * rotates them; React subscribes through useSessionTokens().
 */
type SessionState = {
  ready: boolean;
  tokens: AuthTokens | null;
};

let state: SessionState = { ready: false, tokens: null };
const listeners = new Set<() => void>();

function emit(next: SessionState) {
  state = next;
  listeners.forEach((listener) => listener());
}

export async function restoreSession(): Promise<void> {
  const tokens = await loadTokens();
  emit({ ready: true, tokens });
}

export async function setSessionTokens(tokens: AuthTokens): Promise<void> {
  emit({ ready: true, tokens });
  await saveTokens(tokens);
}

export async function clearSession(): Promise<void> {
  emit({ ready: true, tokens: null });
  await clearTokens();
}

export function getSessionTokens(): AuthTokens | null {
  return state.tokens;
}

export function useSessionState(): SessionState {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    () => state,
    () => state
  );
}
