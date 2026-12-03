import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { QueryClient, QueryClientProvider, useQuery, type UseQueryResult } from "@tanstack/react-query";
import { ApiError } from "../api/client";
import { authApi, profileApi } from "../api/endpoints";
import { queryKeys } from "../api/queryKeys";
import { clearTokens, currentTokens, loadTokens, onTokensChange, saveTokens } from "../api/tokens";
import type { AuthSession, Me } from "../api/types";

type Status = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: Status;
  signIn: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears the local session without calling the API (account deleted). */
  forgetSession: () => Promise<void>;
};

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status > 0 && error.status < 500) {
          return false;
        }
        return failureCount < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

const AuthContext = createContext<AuthContextValue | null>(null);

function AuthState({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<Status>("booting");

  useEffect(() => {
    let active = true;
    loadTokens().then((tokens) => {
      if (active) {
        setStatus(tokens ? "signedIn" : "signedOut");
      }
    });
    const unsubscribe = onTokensChange((tokens) => {
      if (!tokens) {
        setStatus("signedOut");
        queryClient.clear();
      }
    });
    return () => {
      active = false;
      unsubscribe();
    };
  }, []);

  const signIn = useCallback(async (session: AuthSession) => {
    queryClient.clear();
    await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    setStatus("signedIn");
  }, []);

  const forgetSession = useCallback(async () => {
    await clearTokens();
  }, []);

  const signOut = useCallback(async () => {
    const tokens = currentTokens();
    if (tokens) {
      try {
        await authApi.logout(tokens.refreshToken);
      } catch {
        // Local sign-out still proceeds; the session expires server-side.
      }
    }
    await clearTokens();
  }, []);

  const value = useMemo(() => ({ status, signIn, signOut, forgetSession }), [status, signIn, signOut, forgetSession]);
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

export function useMe(): UseQueryResult<Me, Error> {
  const { status } = useAuth();
  return useQuery<Me, Error>({
    queryKey: queryKeys.me,
    queryFn: profileApi.me,
    enabled: status === "signedIn"
  });
}
