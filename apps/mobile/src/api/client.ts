import { API_BASE_URL } from "../config";
import { getSession, setSession, type Session } from "./session";

export type ApiErrorBody = {
  error?: string;
  code?: string;
};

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

export class NetworkError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "NetworkError";
  }
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

type AuthPayload = {
  accessToken: string;
  refreshToken: string;
};

export function apiUrl(path: string): string {
  if (/^https?:\/\//.test(path)) {
    return path;
  }
  return `${API_BASE_URL}${path}`;
}

let refreshInFlight: Promise<Session | null> | null = null;

/**
 * Rotates the refresh token once for all concurrent callers (single-flight)
 * so parallel 401s do not burn the rotated token.
 */
export function refreshSession(): Promise<Session | null> {
  if (refreshInFlight) {
    return refreshInFlight;
  }
  const session = getSession();
  if (!session) {
    return Promise.resolve(null);
  }
  refreshInFlight = (async () => {
    try {
      const res = await fetch(apiUrl("/auth/refresh"), {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ refreshToken: session.refreshToken })
      });
      if (!res.ok) {
        if (res.status === 401) {
          await setSession(null);
        }
        return null;
      }
      const payload = (await res.json()) as AuthPayload;
      const next = { accessToken: payload.accessToken, refreshToken: payload.refreshToken };
      await setSession(next);
      return next;
    } catch {
      return null;
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}

async function send(path: string, options: RequestOptions, accessToken: string | null): Promise<Response> {
  if (!API_BASE_URL) {
    throw new NetworkError("L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const onAbort = () => controller.abort();
  options.signal?.addEventListener("abort", onAbort, { once: true });
  try {
    return await fetch(apiUrl(path), {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (err) {
    if ((err as { name?: string }).name === "AbortError") {
      throw new NetworkError("La requête a expiré. Vérifiez votre connexion.");
    }
    throw new NetworkError("Connexion au serveur impossible. Vérifiez votre réseau.");
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", onAbort);
  }
}

async function toApiError(res: Response): Promise<ApiError> {
  let payload: ApiErrorBody | null = null;
  try {
    payload = (await res.json()) as ApiErrorBody;
  } catch {
    payload = null;
  }
  const fallback = res.status === 429 ? "Trop de tentatives, réessayez dans un instant." : `Erreur ${res.status}`;
  return new ApiError(res.status, payload?.code ?? "unknown", payload?.error ?? fallback);
}

/**
 * Single entry point for every network call of the app. It attaches the
 * access token, transparently refreshes it once on 401, and normalises
 * errors into ApiError / NetworkError.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const useAuth = options.auth !== false;
  let res = await send(path, options, useAuth ? (getSession()?.accessToken ?? null) : null);

  if (res.status === 401 && useAuth && getSession()) {
    const refreshed = await refreshSession();
    if (refreshed) {
      res = await send(path, options, refreshed.accessToken);
    }
  }

  if (!res.ok) {
    throw await toApiError(res);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError || error instanceof NetworkError) {
    return error.message;
  }
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return fallback;
}
