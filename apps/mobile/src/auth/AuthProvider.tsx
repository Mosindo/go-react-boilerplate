import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, setSessionBridge } from "../api/client";
import { authApi } from "../api/endpoints";
import type { AuthSession, AuthUser } from "../api/types";
import { clearTokens, loadTokens, saveTokens, type StoredTokens } from "./tokenStore";

type AuthState = {
  status: "booting" | "signedOut" | "signedIn";
  user: AuthUser | null;
  /** Message shown on the sign-in screen after an involuntary sign-out. */
  notice: string | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  /** Local sign-out after the account was deleted or the session revoked. */
  endSession: (notice?: string) => Promise<void>;
  getAccessToken: () => string | null;
  refreshSession: () => Promise<string | null>;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const tokensRef = useRef<StoredTokens | null>(null);
  const [status, setStatus] = useState<AuthState["status"]>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const endSession = useCallback(
    async (message?: string) => {
      tokensRef.current = null;
      await clearTokens();
      queryClient.clear();
      setUser(null);
      setNotice(message ?? null);
      setStatus("signedOut");
    },
    [queryClient]
  );

  const applySession = useCallback(async (session: AuthSession) => {
    const tokens = { accessToken: session.accessToken, refreshToken: session.refreshToken };
    tokensRef.current = tokens;
    await saveTokens(tokens);
    setUser(session.user);
    setNotice(null);
    setStatus("signedIn");
  }, []);

  const refreshSession = useCallback(async (): Promise<string | null> => {
    const refreshToken = tokensRef.current?.refreshToken;
    if (!refreshToken) {
      return null;
    }
    try {
      const session = await authApi.refresh(refreshToken);
      await applySession(session);
      return session.accessToken;
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        await endSession("Votre session a expiré. Reconnectez-vous.");
      }
      return null;
    }
  }, [applySession, endSession]);

  const getAccessToken = useCallback(() => tokensRef.current?.accessToken ?? null, []);

  useEffect(() => {
    setSessionBridge({ getAccessToken, refresh: refreshSession });
    return () => setSessionBridge(null);
  }, [getAccessToken, refreshSession]);

  useEffect(() => {
    let active = true;
    (async () => {
      const stored = await loadTokens();
      if (!active) {
        return;
      }
      if (!stored) {
        setStatus("signedOut");
        return;
      }
      tokensRef.current = stored;
      try {
        // Validates the stored session (refreshing it transparently if needed).
        const me = await authApi.me();
        if (active) {
          setUser(me);
          setStatus("signedIn");
        }
      } catch (error) {
        if (!active) {
          return;
        }
        if (error instanceof ApiError && (error.status === 401 || error.status === 404)) {
          await endSession();
        } else {
          // Offline at startup: keep the session, screens will retry.
          setStatus("signedIn");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, [endSession]);

  const signIn = useCallback(
    async (email: string, password: string) => {
      await applySession(await authApi.login(email.trim(), password));
    },
    [applySession]
  );

  const signUp = useCallback(
    async (email: string, password: string) => {
      await applySession(await authApi.register(email.trim(), password));
    },
    [applySession]
  );

  const signOut = useCallback(async () => {
    const refreshToken = tokensRef.current?.refreshToken;
    if (refreshToken) {
      try {
        await authApi.logout(refreshToken);
      } catch {
        // Best effort: the local session is cleared anyway.
      }
    }
    await endSession();
  }, [endSession]);

  const value = useMemo<AuthState>(
    () => ({ status, user, notice, signIn, signUp, signOut, endSession, getAccessToken, refreshSession }),
    [status, user, notice, signIn, signUp, signOut, endSession, getAccessToken, refreshSession]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return ctx;
}
