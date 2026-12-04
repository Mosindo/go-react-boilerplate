import React, {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode
} from "react";
import { useQueryClient } from "@tanstack/react-query";
import { fetchMe, logout as logoutRequest, refreshSession } from "../api/auth";
import { configureSession, isApiError } from "../api/client";
import type { AuthSession, AuthUser } from "../api/types";
import { clearTokens, loadTokens, saveTokens, type AuthTokens } from "../store/tokenStore";

type Status = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: Status;
  user: AuthUser | null;
  signIn: (session: AuthSession) => Promise<void>;
  signOut: () => Promise<void>;
  /** Clears the local session without calling the API (account deleted). */
  forgetSession: () => Promise<void>;
  reloadUser: () => Promise<AuthUser | null>;
  getAccessToken: () => string | null;
  refreshAccessToken: () => Promise<string | null>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);
  const tokensRef = useRef<AuthTokens | null>(null);
  const refreshing = useRef<Promise<string | null> | null>(null);

  const forgetSession = useCallback(async () => {
    tokensRef.current = null;
    await clearTokens();
    queryClient.clear();
    setUser(null);
    setStatus("signedOut");
  }, [queryClient]);

  // Single-flight refresh: concurrent 401s share one refresh call.
  const refreshAccessToken = useCallback((): Promise<string | null> => {
    if (refreshing.current) {
      return refreshing.current;
    }
    const current = tokensRef.current;
    if (!current) {
      return Promise.resolve(null);
    }
    refreshing.current = (async () => {
      try {
        const next = await refreshSession(current.refreshToken);
        tokensRef.current = { accessToken: next.accessToken, refreshToken: next.refreshToken };
        await saveTokens(tokensRef.current);
        setUser(next.user);
        return next.accessToken;
      } catch (error) {
        if (isApiError(error) && error.status === 401) {
          await forgetSession();
        }
        return null;
      } finally {
        refreshing.current = null;
      }
    })();
    return refreshing.current;
  }, [forgetSession]);

  const getAccessToken = useCallback(() => tokensRef.current?.accessToken ?? null, []);

  useEffect(() => {
    configureSession({ getAccessToken, refresh: refreshAccessToken });
  }, [getAccessToken, refreshAccessToken]);

  useEffect(() => {
    let active = true;
    (async () => {
      const stored = await loadTokens();
      if (!stored) {
        if (active) setStatus("signedOut");
        return;
      }
      tokensRef.current = stored;
      try {
        const me = await fetchMe();
        if (!active) return;
        setUser(me);
        setStatus("signedIn");
      } catch (error) {
        if (!active) return;
        if (isApiError(error) && (error.status === 401 || error.status === 403)) {
          await forgetSession();
        } else {
          // Offline at boot: keep the stored session, screens will retry.
          setStatus(tokensRef.current ? "signedIn" : "signedOut");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, [forgetSession]);

  const signIn = useCallback(
    async (session: AuthSession) => {
      tokensRef.current = { accessToken: session.accessToken, refreshToken: session.refreshToken };
      await saveTokens(tokensRef.current);
      queryClient.clear();
      setUser(session.user);
      setStatus("signedIn");
    },
    [queryClient]
  );

  const signOut = useCallback(async () => {
    const refreshToken = tokensRef.current?.refreshToken;
    if (refreshToken) {
      try {
        await logoutRequest(refreshToken);
      } catch {
        // Best effort: the local session is cleared anyway.
      }
    }
    await forgetSession();
  }, [forgetSession]);

  const reloadUser = useCallback(async () => {
    try {
      const me = await fetchMe();
      setUser(me);
      return me;
    } catch {
      return null;
    }
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, signIn, signOut, forgetSession, reloadUser, getAccessToken, refreshAccessToken }),
    [status, user, signIn, signOut, forgetSession, reloadUser, getAccessToken, refreshAccessToken]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
