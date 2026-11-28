import React, { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { authApi } from "../api/auth";
import { ApiError } from "../api/client";
import type { AuthResponse, AuthUser } from "../api/types";
import { showToast } from "../ui/Toast";
import { normalizeEmail } from "../utils/validation";
import { queryClient } from "./queryClient";
import { clearSession, getSession, restoreSession, setSession, subscribeSession } from "./session";

type AuthStatus = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: AuthStatus;
  user: AuthUser | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  /** Local sign-out after the server already invalidated the account. */
  forgetSession: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

async function persist(response: AuthResponse) {
  await setSession({ accessToken: response.accessToken, refreshToken: response.refreshToken, user: response.user });
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);

  useEffect(() => {
    const unsubscribe = subscribeSession((session, reason) => {
      setUser(session?.user ?? null);
      setStatus(session ? "signedIn" : "signedOut");
      if (!session) {
        queryClient.clear();
        if (reason === "expired") showToast("Votre session a expiré. Reconnectez-vous.", "info");
      }
    });

    let active = true;
    (async () => {
      const restored = await restoreSession();
      if (!active) return;
      if (!restored) {
        setStatus("signedOut");
        return;
      }
      try {
        // Validates (and refreshes if needed) the stored session.
        const me = await authApi.me();
        if (!active) return;
        const current = getSession();
        if (current) await setSession({ ...current, user: me });
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          await clearSession();
        } else if (active) {
          // Offline: keep the session, screens show their own error states.
          setUser(restored.user);
          setStatus("signedIn");
        }
      }
    })();
    return () => {
      active = false;
      unsubscribe();
    };
  }, []);

  const signIn = useCallback(async (email: string, password: string) => {
    await persist(await authApi.login(normalizeEmail(email), password));
  }, []);

  const signUp = useCallback(async (email: string, password: string) => {
    await persist(await authApi.register(normalizeEmail(email), password));
  }, []);

  const signOut = useCallback(async () => {
    const session = getSession();
    try {
      if (session) await authApi.logout(session.refreshToken);
    } catch {
      // Best effort: the local session is cleared regardless.
    }
    await clearSession();
  }, []);

  const forgetSession = useCallback(async () => {
    await clearSession();
  }, []);

  const value = useMemo(() => ({ status, user, signIn, signUp, signOut, forgetSession }), [status, user, signIn, signUp, signOut, forgetSession]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
