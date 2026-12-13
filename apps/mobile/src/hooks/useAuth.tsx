import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { ApiError } from "../api/client";
import { authApi } from "../api/endpoints";
import { realtime } from "../api/realtime";
import { getTokens, loadSession, onSessionChange, setSession } from "../api/session";
import type { AuthResponse, Me } from "../api/types";
import { keys, queryClient } from "./queryClient";

type AuthStatus = "booting" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: AuthStatus;
  me: Me | null;
  signIn: (response: AuthResponse) => Promise<void>;
  signOut: () => Promise<void>;
  refreshMe: () => Promise<Me | null>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("booting");
  const [me, setMe] = useState<Me | null>(null);

  const resetLocalState = useCallback(() => {
    realtime.stop();
    queryClient.clear();
    setMe(null);
    setStatus("signedOut");
  }, []);

  // Restore the session at startup.
  useEffect(() => {
    let active = true;
    (async () => {
      const restored = await loadSession();
      if (!restored) {
        if (active) setStatus("signedOut");
        return;
      }
      try {
        const current = await authApi.me();
        if (!active) return;
        setMe(current);
        setStatus("signedIn");
      } catch (error) {
        if (!active) return;
        if (error instanceof ApiError && error.status === 401) {
          await setSession(null);
        }
        // Offline at startup with a stored session: stay signed out until
        // the user retries, never show stale private data.
        setStatus("signedOut");
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  // A failed refresh anywhere in the app ends the session here.
  useEffect(
    () =>
      onSessionChange((tokens) => {
        if (!tokens) {
          resetLocalState();
        }
      }),
    [resetLocalState]
  );

  // Realtime runs only while signed in.
  useEffect(() => {
    if (status === "signedIn") {
      realtime.start();
      return () => realtime.stop();
    }
    return undefined;
  }, [status]);

  const signIn = useCallback(async (response: AuthResponse) => {
    queryClient.clear();
    await setSession({ accessToken: response.accessToken, refreshToken: response.refreshToken });
    setMe(response.user);
    queryClient.setQueryData(keys.me, response.user);
    setStatus("signedIn");
  }, []);

  const signOut = useCallback(async () => {
    const tokens = getTokens();
    if (tokens) {
      try {
        await authApi.logout(tokens.refreshToken);
      } catch {
        // Best effort: local sign-out always wins.
      }
    }
    await setSession(null);
  }, []);

  const refreshMe = useCallback(async () => {
    try {
      const current = await authApi.me();
      setMe(current);
      return current;
    } catch {
      return null;
    }
  }, []);

  const value = useMemo(() => ({ status, me, signIn, signOut, refreshMe }), [status, me, signIn, signOut, refreshMe]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return ctx;
}
