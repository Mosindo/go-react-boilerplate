import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import * as authApi from "../api/auth";
import { ApiError } from "../api/client";
import { getSession, loadSession, setSession, subscribeSession } from "../api/session";
import type { AuthUser } from "../api/types";

type Status = "booting" | "unreachable" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: Status;
  user: AuthUser | null;
  retryBoot: () => void;
  signIn: (email: string, password: string) => Promise<void>;
  signUp: (email: string, password: string) => Promise<void>;
  signOut: () => Promise<void>;
  deleteAccount: (password: string) => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AuthUser | null>(null);

  const reset = useCallback(() => {
    setUser(null);
    setStatus("signedOut");
    queryClient.clear();
  }, [queryClient]);

  const [bootAttempt, setBootAttempt] = useState(0);
  const retryBoot = useCallback(() => {
    setStatus("booting");
    setBootAttempt((n) => n + 1);
  }, []);

  useEffect(() => {
    let active = true;
    (async () => {
      const session = await loadSession();
      if (!session) {
        if (active) setStatus("signedOut");
        return;
      }
      try {
        const me = await authApi.me();
        if (active) {
          setUser(me);
          setStatus("signedIn");
        }
      } catch (err) {
        if (err instanceof ApiError) {
          // The session is no longer valid (refresh already attempted).
          await setSession(null);
          if (active) setStatus("signedOut");
          return;
        }
        // Network issue: keep the stored session and offer a retry.
        if (active) setStatus("unreachable");
      }
    })();
    return () => {
      active = false;
    };
  }, [bootAttempt]);

  // A failed refresh (revoked session, deleted account) signs the user out.
  useEffect(
    () =>
      subscribeSession((session) => {
        if (!session) {
          reset();
        }
      }),
    [reset]
  );

  const signIn = useCallback(async (email: string, password: string) => {
    const me = await authApi.login(email, password);
    setUser(me);
    setStatus("signedIn");
  }, []);

  const signUp = useCallback(async (email: string, password: string) => {
    const me = await authApi.register(email, password);
    setUser(me);
    setStatus("signedIn");
  }, []);

  const signOut = useCallback(async () => {
    const session = getSession();
    try {
      if (session) {
        await authApi.logout(session.refreshToken);
      }
    } catch {
      // Best effort: local sign-out always happens.
    }
    await setSession(null);
  }, []);

  const deleteAccount = useCallback(async (password: string) => {
    await authApi.deleteAccount(password);
    await setSession(null);
  }, []);

  const value = useMemo<AuthContextValue>(
    () => ({ status, user, retryBoot, signIn, signUp, signOut, deleteAccount }),
    [status, user, retryBoot, signIn, signUp, signOut, deleteAccount]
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
