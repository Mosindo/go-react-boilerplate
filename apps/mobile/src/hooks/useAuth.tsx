import React, { createContext, useCallback, useContext, useEffect, useMemo } from "react";
import { QueryClientProvider, useQuery } from "@tanstack/react-query";
import { ApiError } from "../api/client";
import { authApi } from "../api/endpoints";
import { clearSession, getSessionTokens, restoreSession, setSessionTokens, useSessionState } from "../api/session";
import type { AccountUser, AuthSession } from "../api/types";
import { queryClient, queryKeys } from "./queryClient";

type AuthContextValue = {
  /** "offline": a session exists but the API could not be reached to confirm it. */
  status: "booting" | "offline" | "signedOut" | "signedIn";
  retry: () => void;
  user: AccountUser | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  /** Local sign-out after the account was deleted server-side. */
  forgetSession: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

function AuthProviderInner({ children }: { children: React.ReactNode }) {
  const session = useSessionState();

  useEffect(() => {
    void restoreSession();
  }, []);

  const accountQuery = useQuery({
    queryKey: queryKeys.account,
    queryFn: authApi.me,
    enabled: session.ready && !!session.tokens,
    staleTime: Infinity
  });

  // A 401 on /me after the client already tried a refresh means the stored
  // session is unusable. Network errors keep the session (offline start).
  const authRejected = accountQuery.error instanceof ApiError && accountQuery.error.status === 401;
  useEffect(() => {
    if (authRejected && session.tokens) {
      void clearSession();
    }
  }, [authRejected, session.tokens]);

  const applySession = useCallback(async (auth: AuthSession) => {
    queryClient.clear();
    queryClient.setQueryData(queryKeys.account, auth.user);
    await setSessionTokens({ accessToken: auth.accessToken, refreshToken: auth.refreshToken });
  }, []);

  const signIn = useCallback(
    async (email: string, password: string) => applySession(await authApi.login(email, password)),
    [applySession]
  );
  const signUp = useCallback(
    async (email: string, password: string) => applySession(await authApi.register(email, password)),
    [applySession]
  );

  const forgetSession = useCallback(async () => {
    await clearSession();
    queryClient.clear();
  }, []);

  const signOut = useCallback(async () => {
    const tokens = getSessionTokens();
    if (tokens) {
      // Best effort: local sign-out must succeed even offline.
      await authApi.logout(tokens.refreshToken).catch(() => undefined);
    }
    await forgetSession();
  }, [forgetSession]);

  let status: AuthContextValue["status"] = "signedOut";
  if (!session.ready || (session.tokens && !accountQuery.data && !accountQuery.isError)) {
    status = "booting";
  } else if (session.tokens && accountQuery.data) {
    status = "signedIn";
  } else if (session.tokens && accountQuery.isError && !authRejected) {
    status = "offline";
  }

  const { refetch } = accountQuery;
  const retry = useCallback(() => void refetch(), [refetch]);

  const value = useMemo<AuthContextValue>(
    () => ({ status, retry, user: accountQuery.data ?? null, signIn, signUp, signOut, forgetSession }),
    [status, retry, accountQuery.data, signIn, signUp, signOut, forgetSession]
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
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
