import { useSyncExternalStore } from "react";
import { authApi } from "../api/endpoints";
import { queryClient } from "../api/queryClient";
import { normalizeEmail } from "../lib/validation";
import { sessionStore, type Session } from "../store/session";

export function useSession(): Session | null {
  return useSyncExternalStore(sessionStore.subscribe, sessionStore.get, sessionStore.get);
}

export function useSessionHydrated(): boolean {
  return useSyncExternalStore(sessionStore.subscribe, sessionStore.isHydrated, sessionStore.isHydrated);
}

export async function signIn(email: string, password: string): Promise<void> {
  const session = await authApi.login(normalizeEmail(email), password);
  queryClient.clear();
  await sessionStore.set(session);
}

export async function signUp(email: string, password: string): Promise<void> {
  const session = await authApi.register(normalizeEmail(email), password);
  queryClient.clear();
  await sessionStore.set(session);
}

export async function signOut(): Promise<void> {
  const session = sessionStore.get();
  if (session) {
    try {
      await authApi.logout(session.refreshToken);
    } catch {
      // Best effort: the local session is cleared regardless.
    }
  }
  await sessionStore.clear();
  queryClient.clear();
}

/** Called after account deletion: the server already revoked everything. */
export async function forgetSession(): Promise<void> {
  await sessionStore.clear();
  queryClient.clear();
}
