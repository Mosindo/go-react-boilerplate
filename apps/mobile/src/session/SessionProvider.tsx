import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { authApi } from "../api/auth";
import { onSessionExpired } from "../api/client";
import type { AuthSession, AuthUser } from "../api/types";
import { showToast } from "../ui/feedback";
import { queryClient } from "./queryClient";
import { clearTokens, currentTokens, loadTokens, saveTokens } from "./tokenStore";

type Status = "booting" | "offline" | "signedOut" | "signedIn";

type SessionContextValue = {
  status: Status;
  user: AuthUser | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears local state after the account was deleted server-side. */
  forgetSession: () => Promise<void>;
  /** Retries restoring the session after a network failure at launch. */
  retry: () => void;
};

const SessionContext = createContext<SessionContextValue | null>(null);

export function SessionProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);

  const reset = useCallback(async () => {
    await clearTokens();
    queryClient.clear();
    setUser(null);
    setStatus("signedOut");
  }, []);

  const apply = useCallback(async (session: AuthSession) => {
    await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    queryClient.clear();
    setUser(session.user);
    setStatus("signedIn");
  }, []);

  useEffect(() => {
    onSessionExpired(() => {
      void reset();
      showToast("Votre session a expiré. Reconnectez-vous.", "error");
    });
    return () => onSessionExpired(null);
  }, [reset]);

  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    (async () => {
      const tokens = await loadTokens();
      if (!tokens) {
        if (active) setStatus("signedOut");
        return;
      }
      try {
        const me = await authApi.me();
        if (active) {
          setUser(me);
          setStatus("signedIn");
        }
      } catch {
        if (!active) return;
        // No tokens left means the refresh failed: the session is over.
        // Otherwise the server is unreachable and the session may still be valid.
        setStatus(currentTokens() === null ? "signedOut" : "offline");
      }
    })();
    return () => {
      active = false;
    };
  }, [attempt]);

  const value = useMemo<SessionContextValue>(
    () => ({
      status,
      user,
      signIn: async (email, password) => apply(await authApi.login(email, password)),
      signUp: async (email, password) => apply(await authApi.register(email, password)),
      signOut: async () => {
        const tokens = currentTokens();
        try {
          if (tokens) {
            await authApi.logout(tokens.refreshToken);
          }
        } catch {
          // Local sign-out always succeeds.
        }
        await reset();
      },
      forgetSession: reset,
      retry: () => {
        setStatus("booting");
        setAttempt((n) => n + 1);
      }
    }),
    [apply, reset, status, user]
  );

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

export function useSession(): SessionContextValue {
  const ctx = useContext(SessionContext);
  if (!ctx) {
    throw new Error("useSession must be used inside SessionProvider");
  }
  return ctx;
}
