import { messageForCode } from "../lib/errors";
import { API_BASE_URL } from "./config";
import { clearTokens, currentTokens, saveTokens } from "./tokens";
import type { AuthSession } from "./types";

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

/** Human readable message for any error thrown by the API layer. */
export function errorMessage(error: unknown, fallback?: string): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  return fallback ?? messageForCode(undefined);
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

let refreshing: Promise<boolean> | null = null;

/** Refreshes the session once even if many requests fail at the same time. */
export function refreshSession(): Promise<boolean> {
  if (!refreshing) {
    refreshing = (async () => {
      const tokens = currentTokens();
      if (!tokens) {
        return false;
      }
      try {
        const session = await rawRequest<AuthSession>("/auth/refresh", {
          method: "POST",
          body: { refreshToken: tokens.refreshToken },
          auth: false
        });
        await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
        return true;
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          await clearTokens();
        }
        return false;
      } finally {
        refreshing = null;
      }
    })();
  }
  return refreshing;
}

async function rawRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "config", messageForCode("config"));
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
  const tokens = currentTokens();
  if (options.auth !== false && tokens) {
    headers.Authorization = `Bearer ${tokens.accessToken}`;
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    const aborted = (error as { name?: string }).name === "AbortError";
    if (aborted && options.signal?.aborted) {
      throw error;
    }
    throw new ApiError(0, aborted ? "timeout" : "network", messageForCode(aborted ? "timeout" : "network"));
  } finally {
    clearTimeout(timeout);
  }

  const text = await response.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = undefined;
    }
  }
  if (!response.ok) {
    const payload = (data ?? {}) as { code?: string; error?: string };
    const code = payload.code ?? `http_${response.status}`;
    throw new ApiError(response.status, code, messageForCode(code));
  }
  return data as T;
}

/**
 * Performs an API request. On 401 the session is refreshed once and the
 * request replayed; if refreshing fails the stored session is cleared, which
 * sends the user back to the sign-in screen.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  try {
    return await rawRequest<T>(path, options);
  } catch (error) {
    // Only an expired/invalid access token is worth a refresh (not e.g. a wrong password).
    const canRetry =
      options.auth !== false &&
      error instanceof ApiError &&
      error.status === 401 &&
      (error.code === "invalid_token" || error.code === "missing_token") &&
      currentTokens();
    if (!canRetry) {
      throw error;
    }
    const refreshed = await refreshSession();
    if (!refreshed) {
      throw error;
    }
    return rawRequest<T>(path, options);
  }
}
