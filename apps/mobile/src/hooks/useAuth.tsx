import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import * as authApi from "../api/auth";
import { onSessionExpired } from "../api/client";
import type { AuthSession, AuthUser } from "../api/types";
import { resetDeck } from "../screens/discover/deckStore";
import { showToast } from "../shared/feedback";
import { clearTokens, getTokensSnapshot, restoreTokens, saveTokens, useTokens } from "../store/tokenStore";
import { normalizeEmail } from "../utils/validation";
import { queryClient, queryKeys } from "./queryClient";

type AuthContextValue = {
  user: AuthUser | null;
  isBooting: boolean;
  isAuthenticated: boolean;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  endSession: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

async function applySession(session: AuthSession) {
  queryClient.clear();
  resetDeck();
  await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
  queryClient.setQueryData(queryKeys.me, session.user);
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const tokens = useTokens();
  const [restoring, setRestoring] = useState(true);

  useEffect(() => {
    let active = true;
    restoreTokens().finally(() => {
      if (active) setRestoring(false);
    });
    onSessionExpired(() => {
      queryClient.clear();
      resetDeck();
      showToast("Votre session a expiré. Reconnectez-vous.", "info");
    });
    return () => {
      active = false;
    };
  }, []);

  const meQuery = useQuery({
    queryKey: queryKeys.me,
    queryFn: authApi.me,
    enabled: !restoring && Boolean(tokens),
    staleTime: 5 * 60_000
  });

  useEffect(() => {
    // A failing /me after refresh attempts means the stored session is unusable.
    if (meQuery.isError && tokens) {
      void clearTokens();
    }
  }, [meQuery.isError, tokens]);

  const signIn = useCallback(async (email: string, password: string) => {
    await applySession(await authApi.login(normalizeEmail(email), password));
  }, []);

  const signUp = useCallback(async (email: string, password: string) => {
    await applySession(await authApi.register(normalizeEmail(email), password));
  }, []);

  const endSession = useCallback(async () => {
    await clearTokens();
    queryClient.clear();
    resetDeck();
  }, []);

  const signOut = useCallback(async () => {
    const refreshToken = getTokensSnapshot()?.refreshToken;
    try {
      if (refreshToken) await authApi.logout(refreshToken);
    } catch {
      // Best effort: local cleanup always happens.
    }
    await endSession();
  }, [endSession]);

  const value = useMemo<AuthContextValue>(
    () => ({
      user: tokens ? (meQuery.data ?? null) : null,
      isBooting: restoring || (Boolean(tokens) && meQuery.isPending),
      isAuthenticated: Boolean(tokens && meQuery.data),
      signIn,
      signUp,
      signOut,
      endSession
    }),
    [endSession, meQuery.data, meQuery.isPending, restoring, signIn, signOut, signUp, tokens]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return ctx;
}
