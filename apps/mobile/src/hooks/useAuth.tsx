import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { fetchMe, logout as logoutRequest } from "../api/auth";
import { restoreTokens, setTokens, subscribeTokens, getTokens } from "../api/session";
import type { AuthResponse, Me } from "../api/types";
import { queryKeys } from "./queryClient";

type AuthStatus = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: AuthStatus;
  me: Me | null;
  meError: Error | null;
  retryMe: () => void;
  signIn: (session: AuthResponse) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears local state without calling the API (used after account deletion). */
  forgetSession: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const client = useQueryClient();
  const [restored, setRestored] = useState(false);
  const [hasTokens, setHasTokens] = useState(false);

  useEffect(() => {
    let active = true;
    restoreTokens()
      .then((tokens) => {
        if (active) {
          setHasTokens(Boolean(tokens));
        }
      })
      .finally(() => {
        if (active) {
          setRestored(true);
        }
      });
    const unsubscribe = subscribeTokens((tokens) => {
      setHasTokens(Boolean(tokens));
      if (!tokens) {
        client.clear();
      }
    });
    return () => {
      active = false;
      unsubscribe();
    };
  }, [client]);

  const meQuery = useQuery({
    queryKey: queryKeys.me,
    queryFn: fetchMe,
    enabled: restored && hasTokens,
    staleTime: 60_000
  });

  const signIn = useCallback(
    async (session: AuthResponse) => {
      client.clear();
      client.setQueryData(queryKeys.me, session.user);
      await setTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    },
    [client]
  );

  const forgetSession = useCallback(async () => {
    await setTokens(null);
  }, []);

  const signOut = useCallback(async () => {
    const refreshToken = getTokens()?.refreshToken;
    if (refreshToken) {
      try {
        await logoutRequest(refreshToken);
      } catch {
        // Best effort: local sign-out always wins.
      }
    }
    await setTokens(null);
  }, []);

  const { refetch } = meQuery;
  const retryMe = useCallback(() => {
    void refetch();
  }, [refetch]);

  const status: AuthStatus = !restored
    ? "booting"
    : !hasTokens
      ? "signedOut"
      : meQuery.data
        ? "signedIn"
        : meQuery.isError
          ? "signedIn"
          : "booting";

  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      me: meQuery.data ?? null,
      meError: meQuery.error,
      retryMe,
      signIn,
      signOut,
      forgetSession
    }),
    [status, meQuery.data, meQuery.error, retryMe, signIn, signOut, forgetSession]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return context;
}
