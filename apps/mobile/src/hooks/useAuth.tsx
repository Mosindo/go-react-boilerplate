import { useQueryClient } from "@tanstack/react-query";
import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { isApiError, setSessionExpiredHandler } from "../api/client";
import { authApi } from "../api/endpoints";
import type { AuthSession, AuthUser } from "../api/types";
import { clearTokens, getTokens, saveTokens } from "../store/tokenStore";
import { toast } from "../ui";

type Status = "booting" | "signedOut" | "signedIn" | "offline";

type AuthContextValue = {
  status: Status;
  user: AuthUser | null;
  signIn: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears local state after the account was deleted server-side. */
  forget: () => Promise<void>;
  retry: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);
  const [attempt, setAttempt] = useState(0);

  const reset = useCallback(async () => {
    await clearTokens();
    queryClient.clear();
    setUser(null);
    setStatus("signedOut");
  }, [queryClient]);

  useEffect(() => {
    setSessionExpiredHandler(() => {
      void reset();
      toast("Ta session a expiré. Reconnecte-toi.", "info");
    });
    return () => setSessionExpiredHandler(null);
  }, [reset]);

  useEffect(() => {
    let active = true;
    (async () => {
      const tokens = await getTokens();
      if (!tokens) {
        if (active) setStatus("signedOut");
        return;
      }
      try {
        const me = await authApi.me();
        if (!active) return;
        setUser(me);
        setStatus("signedIn");
      } catch (error) {
        if (!active) return;
        if (isApiError(error) && error.status === 401) {
          await reset();
        } else {
          setStatus("offline");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, [attempt, reset]);

  const signIn = useCallback(
    async (session: AuthSession) => {
      queryClient.clear();
      await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
      setUser(session.user);
      setStatus("signedIn");
    },
    [queryClient]
  );

  const signOut = useCallback(async () => {
    const tokens = await getTokens();
    if (tokens?.refreshToken) {
      try {
        await authApi.logout(tokens.refreshToken);
      } catch {
        // Best effort: local sign-out always succeeds.
      }
    }
    await reset();
  }, [reset]);

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, signIn, signOut, forget: reset, retry: () => setAttempt((n) => n + 1) }),
    [reset, signIn, signOut, status, user]
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
