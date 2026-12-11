import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { QueryClientProvider } from "@tanstack/react-query";
import { authApi } from "../api/auth";
import type { AuthSession, AuthUser } from "../api/types";
import { queryClient } from "../lib/queryClient";
import { clearTokens, getTokens, loadTokens, saveTokens, subscribeTokens } from "../store/tokenStore";

type AuthStatus = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: AuthStatus;
  user: AuthUser | null;
  signIn: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears the local session without calling the API (e.g. after account deletion). */
  forgetSession: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

function AuthProviderInner({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);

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
        await clearTokens();
        if (active) setStatus("signedOut");
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  // Any code path that drops the tokens (failed refresh, 401) signs the user out everywhere.
  useEffect(
    () =>
      subscribeTokens((tokens) => {
        if (!tokens) {
          setUser(null);
          setStatus((current) => (current === "booting" ? current : "signedOut"));
          queryClient.clear();
        }
      }),
    []
  );

  const signIn = useCallback(async (session: AuthSession) => {
    queryClient.clear();
    await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    setUser(session.user);
    setStatus("signedIn");
  }, []);

  const signOut = useCallback(async () => {
    const refreshToken = getTokens()?.refreshToken;
    if (refreshToken) {
      try {
        await authApi.logout(refreshToken);
      } catch {
        // Best effort: the local session is cleared regardless.
      }
    }
    await clearTokens();
  }, []);

  const forgetSession = useCallback(async () => {
    await clearTokens();
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, signIn, signOut, forgetSession }),
    [forgetSession, signIn, signOut, status, user]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProviderInner>{children}</AuthProviderInner>
    </QueryClientProvider>
  );
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return context;
}
