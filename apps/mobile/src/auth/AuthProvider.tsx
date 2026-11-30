import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { QueryClient, QueryClientProvider, focusManager, useQuery, useQueryClient } from "@tanstack/react-query";
import { AppState, Platform } from "react-native";
import { setSessionListener } from "../api/client";
import { authApi } from "../api/endpoints";
import type { AuthSession, AuthUser } from "../api/types";
import { queryKeys } from "../lib/queryKeys";
import { clearTokens, currentTokens, loadTokens, saveTokens } from "./tokenStore";

type AuthState = {
  status: "booting" | "signedOut" | "signedIn" | "unreachable";
  user: AuthUser | null;
  applySession: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears local state after the server already ended the session (deletion). */
  forgetSession: () => Promise<void>;
  refreshUser: () => Promise<void>;
};

const AuthContext = createContext<AuthState | null>(null);

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (count, error) => {
        const status = (error as { status?: number }).status ?? 0;
        return status >= 500 || status === 0 ? count < 2 : false;
      },
      staleTime: 30_000,
      refetchOnWindowFocus: true
    },
    mutations: { retry: 0 }
  }
});

// React Query's focus manager relies on window focus; map it to app state on native.
if (Platform.OS !== "web") {
  focusManager.setEventListener((handleFocus) => {
    const sub = AppState.addEventListener("change", (state) => handleFocus(state === "active"));
    return () => sub.remove();
  });
}

function AuthStateProvider({ children }: { children: React.ReactNode }) {
  const client = useQueryClient();
  const [hasTokens, setHasTokens] = useState<boolean | null>(null);

  useEffect(() => {
    loadTokens().then((t) => setHasTokens(!!t));
  }, []);

  const meQuery = useQuery({
    queryKey: queryKeys.me,
    queryFn: authApi.me,
    enabled: hasTokens === true,
    staleTime: 60_000
  });

  const forgetSession = useCallback(async () => {
    await clearTokens();
    setHasTokens(false);
    client.clear();
  }, [client]);

  useEffect(() => {
    setSessionListener({
      onRefreshed: (session) => client.setQueryData(queryKeys.me, session.user),
      onExpired: () => {
        setHasTokens(false);
        client.clear();
      }
    });
    return () => setSessionListener(null);
  }, [client]);

  // A stale token that cannot be refreshed ends up here.
  useEffect(() => {
    const status = (meQuery.error as { status?: number } | null)?.status;
    if (status === 401) {
      void forgetSession();
    }
  }, [meQuery.error, forgetSession]);

  const applySession = useCallback(
    async (session: AuthSession) => {
      await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
      client.clear();
      client.setQueryData(queryKeys.me, session.user);
      setHasTokens(true);
    },
    [client]
  );

  const signOut = useCallback(async () => {
    const tokens = currentTokens();
    if (tokens) {
      try {
        await authApi.logout(tokens.refreshToken);
      } catch {
        // Local sign-out still proceeds.
      }
    }
    await forgetSession();
  }, [forgetSession]);

  const refreshUser = useCallback(async () => {
    await client.invalidateQueries({ queryKey: queryKeys.me });
  }, [client]);

  const user = meQuery.data ?? null;
  let status: AuthState["status"];
  if (hasTokens === null) {
    status = "booting";
  } else if (!hasTokens) {
    status = "signedOut";
  } else if (user) {
    status = "signedIn";
  } else if (meQuery.isError) {
    // Tokens exist but the server cannot be reached: offer a retry instead
    // of silently signing the member out.
    status = "unreachable";
  } else {
    status = "booting";
  }

  const value = useMemo<AuthState>(
    () => ({ status, user, applySession, signOut, forgetSession, refreshUser }),
    [status, user, applySession, signOut, forgetSession, refreshUser]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthStateProvider>{children}</AuthStateProvider>
    </QueryClientProvider>
  );
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
