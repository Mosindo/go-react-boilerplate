import { API_BASE_URL } from "../config";
import { clearTokens, currentTokens, saveTokens, type Tokens } from "../session/tokenStore";
import { ApiError } from "./errors";

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

type ErrorPayload = { error?: string; code?: string };

let sessionExpiredHandler: (() => void) | null = null;
let refreshInFlight: Promise<boolean> | null = null;

/** Registers the callback fired when the refresh token is no longer valid. */
export function onSessionExpired(handler: (() => void) | null) {
  sessionExpiredHandler = handler;
}

async function rawRequest(path: string, options: RequestOptions, token: string | null): Promise<Response> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "not_configured", "API base URL is not configured");
  }
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  options.signal?.addEventListener("abort", () => controller.abort(), { once: true });

  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  try {
    return await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      throw new ApiError(0, options.signal?.aborted ? "aborted" : "timeout", "request aborted");
    }
    throw new ApiError(0, "network_error", "network error");
  } finally {
    clearTimeout(timeout);
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  let payload: ErrorPayload = {};
  try {
    payload = (await response.json()) as ErrorPayload;
  } catch {
    payload = {};
  }
  return new ApiError(response.status, payload.code ?? "internal_error", payload.error ?? `HTTP ${response.status}`);
}

/** Exchanges the refresh token once, even when many requests fail together. */
async function refreshTokens(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const tokens = currentTokens();
      if (!tokens?.refreshToken) {
        return false;
      }
      try {
        const response = await rawRequest(
          "/auth/refresh",
          { method: "POST", body: { refreshToken: tokens.refreshToken } },
          null
        );
        if (!response.ok) {
          return false;
        }
        const next = (await response.json()) as Tokens;
        await saveTokens({ accessToken: next.accessToken, refreshToken: next.refreshToken });
        return true;
      } catch {
        return false;
      }
    })().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const useAuth = options.auth !== false;
  let response = await rawRequest(path, options, useAuth ? (currentTokens()?.accessToken ?? null) : null);

  if (response.status === 401 && useAuth && currentTokens()) {
    const refreshed = await refreshTokens();
    if (refreshed) {
      response = await rawRequest(path, options, currentTokens()?.accessToken ?? null);
    } else {
      await clearTokens();
      sessionExpiredHandler?.();
    }
  }

  if (!response.ok) {
    throw await toApiError(response);
  }
  if (response.status === 204 || response.status === 202) {
    return undefined as T;
  }
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}
