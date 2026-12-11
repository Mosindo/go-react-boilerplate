import { showGlobalError } from "../shared/feedback";
import { clearTokens, getTokens, saveTokens, type AuthTokens } from "../store/tokenStore";
import { API_BASE_URL } from "./config";
import { errorMessagesByCode } from "./errorMessages";

export class ApiError extends Error {
  public readonly status: number;
  public readonly code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  timeoutMs?: number;
  signal?: AbortSignal;
};

type ErrorPayload = { error?: string; code?: string };

const NETWORK_MESSAGE = "Connexion impossible. Vérifiez votre réseau et réessayez.";

let refreshInFlight: Promise<AuthTokens | null> | null = null;

/** Exchanges the refresh token once for all concurrent callers (single flight). */
export function refreshTokens(): Promise<AuthTokens | null> {
  if (refreshInFlight) {
    return refreshInFlight;
  }
  const current = getTokens();
  if (!current?.refreshToken) {
    return Promise.resolve(null);
  }
  refreshInFlight = (async () => {
    try {
      const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ refreshToken: current.refreshToken })
      });
      if (response.status === 401) {
        await clearTokens();
        return null;
      }
      if (!response.ok) {
        return null;
      }
      const data = (await response.json()) as AuthTokens;
      const next = { accessToken: data.accessToken, refreshToken: data.refreshToken };
      await saveTokens(next);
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
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const forwardAbort = () => controller.abort();
  options.signal?.addEventListener("abort", forwardAbort, { once: true });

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

  try {
    return await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } finally {
    clearTimeout(timeoutId);
    options.signal?.removeEventListener("abort", forwardAbort);
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  let payload: ErrorPayload | null = null;
  try {
    payload = (await response.json()) as ErrorPayload;
  } catch {
    payload = null;
  }
  const code = payload?.code ?? (response.status === 429 ? "rate_limited" : "unknown");
  const message = errorMessagesByCode[code] ?? payload?.error ?? `Erreur inattendue (${response.status})`;
  return new ApiError(response.status, code, message);
}

/**
 * Single entry point for REST calls. Adds the access token, transparently refreshes it once on
 * 401, maps errors to ApiError and surfaces network/server failures in the global banner.
 */
export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  if (!API_BASE_URL) {
    const message = "API non configurée : définissez EXPO_PUBLIC_API_URL.";
    showGlobalError(message);
    throw new ApiError(0, "not_configured", message);
  }
  const useAuth = options.auth !== false;

  let response: Response;
  try {
    response = await send(path, options, useAuth ? getTokens()?.accessToken ?? null : null);
    if (response.status === 401 && useAuth && getTokens()?.refreshToken) {
      const refreshed = await refreshTokens();
      if (refreshed) {
        response = await send(path, options, refreshed.accessToken);
      }
    }
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError" && options.signal?.aborted) {
      throw error;
    }
    showGlobalError(NETWORK_MESSAGE);
    throw new ApiError(0, "network_error", NETWORK_MESSAGE);
  }

  if (!response.ok) {
    const error = await toApiError(response);
    if (response.status >= 500) {
      showGlobalError("Le service rencontre un problème. Réessayez dans un instant.");
    }
    if (response.status === 401 && useAuth) {
      await clearTokens();
    }
    throw error;
  }

  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError || error instanceof Error) {
    return error.message || fallback;
  }
  return fallback;
}
