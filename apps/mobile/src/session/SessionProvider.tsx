import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ApiError, onSessionExpired } from "../api/client";
import { authApi } from "../api/endpoints";
import type { AuthResponse, User } from "../api/types";
import { clearTokens, getTokens, saveTokens } from "../store/tokenStore";

type Status = "booting" | "signedOut" | "signedIn";

type SessionValue = {
  status: Status;
  user: User | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears local state after the server already ended the session. */
  forgetSession: () => Promise<void>;
};

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
          return false;
        }
        return failureCount < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

const SessionContext = createContext<SessionValue | null>(null);

export function SessionProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<User | null>(null);

  const forgetSession = useCallback(async () => {
    await clearTokens();
    queryClient.clear();
    setUser(null);
    setStatus("signedOut");
  }, []);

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
        if (active) {
          setUser(me);
          setStatus("signedIn");
        }
      } catch (error) {
        if (!active) return;
        if (error instanceof ApiError && error.status === 401) {
          await forgetSession();
        } else {
          // Offline at launch: keep the session, screens will retry.
          setStatus("signedIn");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, [forgetSession]);

  useEffect(() => onSessionExpired(() => void forgetSession()), [forgetSession]);

  const apply = useCallback(async (res: AuthResponse) => {
    await saveTokens({ accessToken: res.accessToken, refreshToken: res.refreshToken });
    queryClient.clear();
    setUser(res.user);
    setStatus("signedIn");
  }, []);

  const signIn = useCallback(async (email: string, password: string) => apply(await authApi.login(email, password)), [apply]);
  const signUp = useCallback(async (email: string, password: string) => apply(await authApi.register(email, password)), [apply]);

  const signOut = useCallback(async () => {
    const tokens = await getTokens();
    if (tokens?.refreshToken) {
      try {
        await authApi.logout(tokens.refreshToken);
      } catch {
        // Best effort: local sign-out always wins.
      }
    }
    await forgetSession();
  }, [forgetSession]);

  const value = useMemo(
    () => ({ status, user, signIn, signUp, signOut, forgetSession }),
    [status, user, signIn, signUp, signOut, forgetSession]
  );

  return (
    <QueryClientProvider client={queryClient}>
      <SessionContext.Provider value={value}>{children}</SessionContext.Provider>
    </QueryClientProvider>
  );
}

export function useSession(): SessionValue {
  const ctx = useContext(SessionContext);
  if (!ctx) {
    throw new Error("useSession must be used inside SessionProvider");
  }
  return ctx;
}
