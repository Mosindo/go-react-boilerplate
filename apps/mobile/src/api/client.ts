import { Platform } from "react-native";
import { clearTokens, currentTokens, saveTokens } from "../auth/tokenStore";
import type { AuthSession } from "./types";

function resolveBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Android emulators reach the host machine through 10.0.2.2.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveBaseUrl();

/** Absolute URL for a path returned by the API (photos are relative). */
export function mediaUrl(path: string): string {
  return /^https?:\/\//.test(path) ? path : `${API_BASE_URL}${path}`;
}

export function websocketUrl(path: string): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}${path}`;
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

type SessionListener = {
  onRefreshed: (session: AuthSession) => void;
  onExpired: () => void;
};

let listener: SessionListener | null = null;

/** The auth provider registers here to learn about refreshes and expiry. */
export function setSessionListener(next: SessionListener | null) {
  listener = next;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

async function rawRequest(path: string, options: RequestOptions, token: string | null): Promise<Response> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "not_configured", "L'adresse du serveur n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const onAbort = () => controller.abort();
  options.signal?.addEventListener("abort", onAbort);
  try {
    return await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (err) {
    if (options.signal?.aborted) {
      throw err;
    }
    if ((err as { name?: string }).name === "AbortError") {
      throw new ApiError(0, "timeout", "Le serveur met trop de temps à répondre.");
    }
    throw new ApiError(0, "network", "Connexion impossible. Vérifiez votre réseau.");
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", onAbort);
  }
}

let refreshInFlight: Promise<string | null> | null = null;

/**
 * Rotates the refresh token once, even if many requests hit a 401 together.
 * Resolves to null only when the server rejects the refresh token; transient
 * failures (network, 5xx) throw so the session is kept.
 */
async function refreshAccessToken(): Promise<string | null> {
  if (refreshInFlight) {
    return refreshInFlight;
  }
  refreshInFlight = (async () => {
    const tokens = currentTokens();
    if (!tokens?.refreshToken) {
      return null;
    }
    const res = await rawRequest("/auth/refresh", { method: "POST", body: { refreshToken: tokens.refreshToken } }, null);
    if (res.status === 401 || res.status === 400) {
      return null;
    }
    if (!res.ok) {
      throw await parseError(res);
    }
    const session = (await res.json()) as AuthSession;
    await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
    listener?.onRefreshed(session);
    return session.accessToken;
  })();
  try {
    return await refreshInFlight;
  } finally {
    refreshInFlight = null;
  }
}

async function parseError(res: Response): Promise<ApiError> {
  let code = "http_error";
  let message = `Erreur ${res.status}`;
  try {
    const data = (await res.json()) as { error?: string; code?: string };
    code = data.code ?? code;
    message = data.error ?? message;
  } catch {
    // Non JSON body.
  }
  return new ApiError(res.status, code, message);
}

/** Typed JSON request with transparent access-token refresh. */
export async function api<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  const auth = options.auth ?? true;
  let res = await rawRequest(path, options, auth ? (currentTokens()?.accessToken ?? null) : null);

  if (res.status === 401 && auth && currentTokens()) {
    const token = await refreshAccessToken();
    if (token) {
      res = await rawRequest(path, options, token);
    }
    if (!token || res.status === 401) {
      await clearTokens();
      listener?.onExpired();
    }
  }

  if (!res.ok) {
    throw await parseError(res);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}
