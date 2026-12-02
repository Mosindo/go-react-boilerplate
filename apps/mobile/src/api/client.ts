import { Platform } from "react-native";
import { clearTokens, currentTokens, saveTokens } from "../store/tokenStore";
import type { AuthResponse } from "./types";

function resolveBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) return explicit.replace(/\/+$/, "");
  if (__DEV__) return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  return "";
}

export const API_BASE_URL = resolveBaseUrl();

/** Turns an API-relative media URL (signed photo URL) into an absolute one. */
export function mediaUrl(path: string | undefined | null): string | null {
  if (!path) return null;
  return /^https?:\/\//.test(path) ? path : `${API_BASE_URL}${path}`;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError || error instanceof Error) return error.message || fallback;
  return fallback;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

let refreshInFlight: Promise<boolean> | null = null;

/** Exchanges the refresh token once, even if several requests hit a 401 at the same time. */
export function refreshSession(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const tokens = currentTokens();
      if (!tokens?.refreshToken) return false;
      try {
        const res = await send<AuthResponse>("/auth/refresh", { method: "POST", body: { refreshToken: tokens.refreshToken }, auth: false });
        await saveTokens({ accessToken: res.accessToken, refreshToken: res.refreshToken });
        return true;
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          await clearTokens();
        }
        return false;
      } finally {
        refreshInFlight = null;
      }
    })();
  }
  return refreshInFlight;
}

async function send<T>(path: string, options: RequestOptions): Promise<T> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "no_api_url", "L'URL de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  const token = options.auth === false ? null : currentTokens()?.accessToken;
  if (token) headers.Authorization = `Bearer ${token}`;

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  options.signal?.addEventListener("abort", () => controller.abort(), { once: true });

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, { method: options.method ?? "GET", headers, body, signal: controller.signal });
  } catch {
    if (options.signal?.aborted) throw new ApiError(0, "aborted", "Requête annulée.");
    throw new ApiError(0, "network", "Connexion impossible. Vérifiez votre réseau et réessayez.");
  } finally {
    clearTimeout(timeout);
  }

  const text = await response.text();
  let payload: unknown = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = null;
    }
  }
  if (!response.ok) {
    const data = (payload ?? {}) as { error?: string; code?: string };
    throw new ApiError(response.status, data.code ?? "http_error", data.error ?? `Erreur ${response.status}`);
  }
  return payload as T;
}

/**
 * Single entry point for every network call of the app. UI code never calls fetch
 * directly. Expired access tokens are refreshed transparently and the call retried once.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  try {
    return await send<T>(path, options);
  } catch (error) {
    const canRetry =
      options.auth !== false && error instanceof ApiError && error.status === 401 && (error.code === "invalid_token" || error.code === "session_revoked");
    if (canRetry && currentTokens()?.refreshToken && (await refreshSession())) {
      return send<T>(path, options);
    }
    throw error;
  }
}
