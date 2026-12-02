import React, { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { ApiError } from "../api/client";
import { authApi } from "../api/lueur";
import type { AccountUser, AuthResponse } from "../api/types";
import { clearTokens, currentTokens, loadTokens, onTokensChange, saveTokens } from "../store/tokenStore";
import { queryClient } from "./queryClient";

type Status = "booting" | "offline" | "signedOut" | "signedIn";

type AuthContextValue = {
  status: Status;
  user: AccountUser | null;
  signIn: (response: AuthResponse) => Promise<void>;
  signOut: () => Promise<void>;
  reloadUser: () => Promise<void>;
  retryBoot: () => void;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<Status>("booting");
  const [user, setUser] = useState<AccountUser | null>(null);
  const [bootAttempt, setBootAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    (async () => {
      const tokens = await loadTokens();
      if (!active) return;
      if (!tokens) {
        setStatus("signedOut");
        return;
      }
      try {
        const me = await authApi.me();
        if (!active) return;
        setUser(me);
        setStatus("signedIn");
      } catch (error) {
        if (!active) return;
        if (error instanceof ApiError && error.status === 401) {
          await clearTokens();
          setStatus("signedOut");
        } else {
          setStatus("offline");
        }
      }
    })();
    return () => {
      active = false;
    };
  }, [bootAttempt]);

  // Any code path that clears tokens (failed refresh, account deletion) signs the user out.
  useEffect(
    () =>
      onTokensChange((tokens) => {
        if (!tokens) {
          setUser(null);
          setStatus("signedOut");
          queryClient.clear();
        }
      }),
    []
  );

  const signIn = useCallback(async (response: AuthResponse) => {
    queryClient.clear();
    await saveTokens({ accessToken: response.accessToken, refreshToken: response.refreshToken });
    setUser(response.user);
    setStatus("signedIn");
  }, []);

  const signOut = useCallback(async () => {
    const refreshToken = currentTokens()?.refreshToken;
    if (refreshToken) {
      await authApi.logout(refreshToken).catch(() => undefined);
    }
    await clearTokens();
  }, []);

  const reloadUser = useCallback(async () => {
    const me = await authApi.me();
    setUser(me);
  }, []);

  const retryBoot = useCallback(() => {
    setStatus("booting");
    setBootAttempt((n) => n + 1);
  }, []);

  const value = useMemo(() => ({ status, user, signIn, signOut, reloadUser, retryBoot }), [status, user, signIn, signOut, reloadUser, retryBoot]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
