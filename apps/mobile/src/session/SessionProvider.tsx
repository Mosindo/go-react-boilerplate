import React, { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { fetchMe, logout as logoutRequest } from "../api/auth";
import { errorMessage, isApiError, onSessionExpired } from "../api/client";
import { queryKeys } from "../api/queryKeys";
import type { AuthResponse, Me } from "../api/types";
import { showToast } from "../shared/ui";
import { clearTokens, peekTokens, restoreTokens, saveTokens, subscribeTokens, type AuthTokens } from "../store/tokenStore";

export type SessionStatus = "booting" | "error" | "signedOut" | "onboarding" | "ready";

type SessionContextValue = {
  status: SessionStatus;
  me: Me | null;
  bootError: string | null;
  signIn: (session: AuthResponse) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears local state after the server already removed the account. */
  forgetSession: () => Promise<void>;
  refreshMe: () => Promise<void>;
};

const SessionContext = createContext<SessionContextValue | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [tokens, setTokens] = useState<AuthTokens | null>(peekTokens());
  const [restoring, setRestoring] = useState(true);

  useEffect(() => subscribeTokens(setTokens), []);

  useEffect(() => {
    let active = true;
    restoreTokens()
      .then((restored) => {
        if (active) {
          setTokens(restored);
        }
      })
      .finally(() => {
        if (active) {
          setRestoring(false);
        }
      });
    return () => {
      active = false;
    };
  }, []);

  const signedIn = Boolean(tokens);

  const meQuery = useQuery({
    queryKey: queryKeys.me,
    queryFn: fetchMe,
    enabled: !restoring && signedIn,
    staleTime: 60_000,
    retry: 1
  });

  const forgetSession = useCallback(async () => {
    await clearTokens();
    queryClient.clear();
  }, [queryClient]);

  useEffect(
    () =>
      onSessionExpired(() => {
        queryClient.clear();
        showToast({ title: "Signed out", body: "Your session ended. Please sign in again.", tone: "info" });
      }),
    [queryClient]
  );

  const signIn = useCallback(
    async (session: AuthResponse) => {
      queryClient.clear();
      queryClient.setQueryData(queryKeys.me, session.user);
      await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    },
    [queryClient]
  );

  const signOut = useCallback(async () => {
    const refreshToken = peekTokens()?.refreshToken;
    if (refreshToken) {
      try {
        await logoutRequest(refreshToken);
      } catch {
        // Logging out locally still succeeds when the network is unavailable.
      }
    }
    await forgetSession();
  }, [forgetSession]);

  const refreshMe = useCallback(async () => {
    await queryClient.invalidateQueries({ queryKey: queryKeys.me });
  }, [queryClient]);

  const me = signedIn ? (meQuery.data ?? null) : null;
  let status: SessionStatus;
  if (restoring || (signedIn && !me && meQuery.isPending)) {
    status = "booting";
  } else if (signedIn && !me && meQuery.isError) {
    status = "error";
  } else if (!signedIn || !me) {
    status = "signedOut";
  } else {
    status = me.profileCompleted ? "ready" : "onboarding";
  }

  // A stored token that can no longer load the account (deleted user, revoked session) signs out.
  useEffect(() => {
    const error = meQuery.error;
    if (signedIn && !meQuery.data && isApiError(error) && (error.status === 401 || error.status === 404)) {
      void forgetSession();
    }
  }, [forgetSession, meQuery.data, meQuery.error, signedIn]);

  const bootError = status === "error" ? errorMessage(meQuery.error) : null;

  const value = useMemo<SessionContextValue>(
    () => ({ status, me, bootError, signIn, signOut, forgetSession, refreshMe }),
    [bootError, forgetSession, me, refreshMe, signIn, signOut, status]
  );

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

export function useSession(): SessionContextValue {
  const context = useContext(SessionContext);
  if (!context) {
    throw new Error("useSession must be used inside SessionProvider");
  }
  return context;
}
