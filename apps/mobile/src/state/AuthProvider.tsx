import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { authApi } from "../api/endpoints";
import { currentTokens, loadTokens, onTokensChange, setTokens } from "../api/session";
import type { AuthSession, AuthUser } from "../api/types";
import { ApiError } from "../api/client";
import { queryClient } from "./queryClient";

type AuthStatus = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: AuthStatus;
  user: AuthUser | null;
  signIn: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Local cleanup after the account was deleted server-side. */
  forget: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);

  useEffect(() => {
    let active = true;
    (async () => {
      const tokens = await loadTokens();
      if (!tokens) {
        if (active) {
          setStatus("signedOut");
        }
        return;
      }
      try {
        const me = await authApi.me();
        if (active) {
          setUser(me);
          setStatus("signedIn");
        }
      } catch (error) {
        // Offline at boot: keep the session, screens will show retry states.
        if (error instanceof ApiError && error.status === 0 && currentTokens()) {
          if (active) {
            setStatus("signedIn");
          }
          return;
        }
        await setTokens(null);
        if (active) {
          setStatus("signedOut");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  // A failed refresh anywhere clears the tokens: reflect it immediately.
  useEffect(
    () =>
      onTokensChange((tokens) => {
        if (!tokens) {
          queryClient.clear();
          setUser(null);
          setStatus("signedOut");
        }
      }),
    []
  );

  const signIn = useCallback(async (session: AuthSession) => {
    queryClient.clear();
    await setTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    setUser(session.user);
    setStatus("signedIn");
  }, []);

  const forget = useCallback(async () => {
    await setTokens(null);
  }, []);

  const signOut = useCallback(async () => {
    const refreshToken = currentTokens()?.refreshToken;
    if (refreshToken) {
      try {
        await authApi.logout(refreshToken);
      } catch {
        // Best effort: local sign-out always succeeds.
      }
    }
    await setTokens(null);
  }, []);

  const value = useMemo(() => ({ status, user, signIn, signOut, forget }), [status, user, signIn, signOut, forget]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
