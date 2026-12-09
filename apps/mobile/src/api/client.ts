import { API_BASE_URL } from "./config";
import { currentTokens, setTokens, type StoredTokens } from "./session";

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
  }
}

export const NETWORK_ERROR = "network_error";

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  auth?: boolean;
  timeoutMs?: number;
};

let refreshing: Promise<StoredTokens | null> | null = null;

/** Exchanges the refresh token once, even if many requests hit a 401 together. */
export function refreshTokens(): Promise<StoredTokens | null> {
  if (!refreshing) {
    refreshing = (async () => {
      const tokens = currentTokens();
      if (!tokens?.refreshToken) {
        return null;
      }
      try {
        const res = await rawRequest<{ accessToken: string; refreshToken: string }>("/auth/refresh", {
          method: "POST",
          body: { refreshToken: tokens.refreshToken },
          auth: false
        });
        const next = { accessToken: res.accessToken, refreshToken: res.refreshToken };
        await setTokens(next);
        return next;
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          await setTokens(null);
        }
        return null;
      } finally {
        refreshing = null;
      }
    })();
  }
  return refreshing;
}

async function rawRequest<T>(
  path: string,
  { method = "GET", body, auth = true, timeoutMs = 15_000 }: RequestOptions
): Promise<T> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "config", "L'URL de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  const isForm = typeof FormData !== "undefined" && body instanceof FormData;
  if (body !== undefined && !isForm) {
    headers["Content-Type"] = "application/json";
  }
  const token = currentTokens()?.accessToken;
  if (auth && token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : isForm ? (body as FormData) : JSON.stringify(body),
      signal: controller.signal
    });
  } catch {
    throw new ApiError(0, NETWORK_ERROR, "Connexion impossible. Vérifiez votre réseau et réessayez.");
  } finally {
    clearTimeout(timer);
  }

  const text = await response.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }
  if (!response.ok) {
    const payload = (data ?? {}) as { error?: string; code?: string };
    throw new ApiError(response.status, payload.code ?? "http_error", payload.error ?? `Erreur ${response.status}`);
  }
  return data as T;
}

/** Authenticated API call with one transparent retry after a token refresh. */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  try {
    return await rawRequest<T>(path, options);
  } catch (error) {
    const canRetry = options.auth !== false && error instanceof ApiError && error.status === 401 && currentTokens();
    if (!canRetry) {
      throw error;
    }
    const next = await refreshTokens();
    if (!next) {
      throw error;
    }
    return rawRequest<T>(path, options);
  }
}

export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  return error instanceof Error && error.message ? error.message : fallback;
}
