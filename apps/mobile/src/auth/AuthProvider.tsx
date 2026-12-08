import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { authApi } from "../api/auth";
import { ApiError, configureSession } from "../api/client";
import type { AuthSession, AuthUser } from "../api/types";
import { clearTokens, loadTokens, saveTokens, type StoredTokens } from "./tokenStore";

type Status = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: Status;
  user: AuthUser | null;
  /** Set when the session ended without the user asking (expired, revoked). */
  notice: string | null;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  deleteAccount: (password: string) => Promise<void>;
  clearNotice: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const tokensRef = useRef<StoredTokens | null>(null);
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const applySession = useCallback(async (session: AuthSession) => {
    const tokens = { accessToken: session.accessToken, refreshToken: session.refreshToken };
    tokensRef.current = tokens;
    await saveTokens(tokens);
    setUser(session.user);
    setStatus("signedIn");
  }, []);

  const resetLocal = useCallback(
    async (message: string | null) => {
      tokensRef.current = null;
      await clearTokens();
      queryClient.clear();
      setUser(null);
      setNotice(message);
      setStatus("signedOut");
    },
    [queryClient]
  );

  const refresh = useCallback(async (): Promise<boolean> => {
    const current = tokensRef.current;
    if (!current) {
      return false;
    }
    try {
      await applySession(await authApi.refresh(current.refreshToken));
      return true;
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        return false;
      }
      throw error;
    }
  }, [applySession]);

  useEffect(() => {
    configureSession({
      getAccessToken: () => tokensRef.current?.accessToken ?? null,
      refresh,
      onUnauthorized: () => {
        void resetLocal("Your session has expired. Please sign in again.");
      }
    });
    return () => configureSession(null);
  }, [refresh, resetLocal]);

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
        // Rotating the refresh token both validates the session and renews it.
        if (!(await refresh())) {
          await resetLocal(null);
        }
      } catch {
        // Offline at boot: keep the stored session, requests will retry later.
        try {
          setUser(await authApi.me());
          setStatus("signedIn");
        } catch {
          setStatus("signedIn");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, [refresh, resetLocal]);

  const signIn = useCallback(
    async (email: string, password: string) => {
      setNotice(null);
      await applySession(await authApi.login(email, password));
    },
    [applySession]
  );

  const signUp = useCallback(
    async (email: string, password: string) => {
      setNotice(null);
      await applySession(await authApi.register(email, password));
    },
    [applySession]
  );

  const signOut = useCallback(async () => {
    const refreshToken = tokensRef.current?.refreshToken;
    if (refreshToken) {
      try {
        await authApi.logout(refreshToken);
      } catch {
        // Best effort: the local session is cleared regardless.
      }
    }
    await resetLocal(null);
  }, [resetLocal]);

  const deleteAccount = useCallback(
    async (password: string) => {
      await authApi.deleteAccount(password);
      await resetLocal("Your account and all of its data have been deleted.");
    },
    [resetLocal]
  );

  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      user,
      notice,
      signIn,
      signUp,
      signOut,
      deleteAccount,
      clearNotice: () => setNotice(null)
    }),
    [deleteAccount, notice, signIn, signOut, signUp, status, user]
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
