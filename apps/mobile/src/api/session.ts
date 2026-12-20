import { deleteTokens, loadTokens, persistTokens, type AuthTokens } from "../store/tokenStore";

type Listener = (tokens: AuthTokens | null) => void;

let current: AuthTokens | null = null;
const listeners = new Set<Listener>();

export function getTokens(): AuthTokens | null {
  return current;
}

export async function restoreTokens(): Promise<AuthTokens | null> {
  current = await loadTokens();
  return current;
}

export async function setTokens(tokens: AuthTokens | null): Promise<void> {
  current = tokens;
  if (tokens) {
    await persistTokens(tokens);
  } else {
    await deleteTokens();
  }
  listeners.forEach((listener) => listener(tokens));
}

export function subscribeTokens(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}
