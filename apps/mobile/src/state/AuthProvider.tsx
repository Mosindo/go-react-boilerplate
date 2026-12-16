import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { QueryClientProvider, useQuery } from "@tanstack/react-query";
import { authApi } from "../api/endpoints";
import { getSession, onSessionChange, restoreSession, setSession } from "../api/session";
import type { AuthResponse, Me } from "../api/types";
import { queryClient, queryKeys } from "./queryClient";

type AuthContextValue = {
  status: "booting" | "signedOut" | "signedIn";
  me: Me | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  /** Called after the account is deleted or the session is revoked. */
  forgetSession: () => Promise<void>;
  refreshMe: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

function AuthState({ children }: { children: React.ReactNode }) {
  const [booted, setBooted] = useState(false);
  const [hasSession, setHasSession] = useState(false);

  useEffect(() => {
    let active = true;
    void restoreSession().then((tokens) => {
      if (active) {
        setHasSession(Boolean(tokens));
        setBooted(true);
      }
    });
    const unsubscribe = onSessionChange((tokens) => {
      setHasSession(Boolean(tokens));
      if (!tokens) {
        queryClient.clear();
      }
    });
    return () => {
      active = false;
      unsubscribe();
    };
  }, []);

  const meQuery = useQuery({
    queryKey: queryKeys.me,
    queryFn: authApi.me,
    enabled: booted && hasSession,
    staleTime: 60_000
  });

  // A definitive auth failure (refresh token rejected) clears the session in
  // the API client; any other error keeps the user signed in (e.g. offline).
  const applyAuth = useCallback(async (response: AuthResponse) => {
    queryClient.clear();
    queryClient.setQueryData(queryKeys.me, response.user);
    await setSession({ accessToken: response.accessToken, refreshToken: response.refreshToken });
  }, []);

  const signIn = useCallback(async (email: string, password: string) => {
    await applyAuth(await authApi.login(email.trim(), password));
  }, [applyAuth]);

  const signUp = useCallback(async (email: string, password: string) => {
    await applyAuth(await authApi.register(email.trim(), password));
  }, [applyAuth]);

  const forgetSession = useCallback(async () => {
    await setSession(null);
    queryClient.clear();
  }, []);

  const signOut = useCallback(async () => {
    const session = getSession();
    try {
      if (session) {
        await authApi.logout(session.refreshToken);
      }
    } catch {
      // Best effort: local sign-out always succeeds.
    }
    await forgetSession();
  }, [forgetSession]);

  const refreshMe = useCallback(async () => {
    await queryClient.invalidateQueries({ queryKey: queryKeys.me });
  }, []);

  const status: AuthContextValue["status"] = !booted
    ? "booting"
    : !hasSession
      ? "signedOut"
      : meQuery.data
        ? "signedIn"
        : meQuery.isError
          ? "signedIn"
          : "booting";

  const value = useMemo<AuthContextValue>(
    () => ({ status, me: meQuery.data ?? null, signIn, signUp, signOut, forgetSession, refreshMe }),
    [forgetSession, meQuery.data, refreshMe, signIn, signOut, signUp, status]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthState>{children}</AuthState>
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
