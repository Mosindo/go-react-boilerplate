import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ApiError } from "../api/client";
import { authApi } from "../api/endpoints";
import { getTokens, restoreTokens, setTokens, subscribeTokens } from "../api/session";
import type { AuthSession, AuthUser } from "../api/types";

type Status = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: Status;
  user: AuthUser | null;
  signIn: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Local cleanup after the account was deleted server-side. */
  forget: () => Promise<void>;
};

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) return false;
        return failureCount < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);

  useEffect(() => {
    let active = true;
    (async () => {
      const tokens = await restoreTokens();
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
      } catch (error) {
        // Offline at launch: keep the stored session instead of logging out.
        if (error instanceof ApiError && error.status === 0 && active) {
          setStatus("signedIn");
          return;
        }
        await setTokens(null);
        if (active) setStatus("signedOut");
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  // Session restored while offline: fetch the account once the API is reachable.
  useEffect(() => {
    if (status !== "signedIn" || user) return;
    const timer = setInterval(() => {
      authApi
        .me()
        .then(setUser)
        .catch(() => undefined);
    }, 5000);
    return () => clearInterval(timer);
  }, [status, user]);

  // A failed refresh anywhere in the app clears the tokens: reflect it here.
  useEffect(
    () =>
      subscribeTokens((tokens) => {
        if (!tokens) {
          setUser(null);
          setStatus("signedOut");
          queryClient.clear();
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

  const signOut = useCallback(async () => {
    const refreshToken = getTokens()?.refreshToken;
    if (refreshToken) {
      authApi.logout(refreshToken).catch(() => undefined);
    }
    await setTokens(null);
  }, []);

  const forget = useCallback(async () => {
    await setTokens(null);
  }, []);

  const value = useMemo(() => ({ status, user, signIn, signOut, forget }), [status, user, signIn, signOut, forget]);
  return (
    <QueryClientProvider client={queryClient}>
      <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
    </QueryClientProvider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
