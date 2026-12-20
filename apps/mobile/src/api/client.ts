import { showToast } from "../ui/feedbackStore";
import { API_BASE_URL, networkHint } from "./config";
import { getTokens, setTokens } from "./session";
import type { AuthResponse } from "./types";

const REQUEST_TIMEOUT_MS = 15_000;
const UPLOAD_TIMEOUT_MS = 60_000;

type ErrorPayload = {
  error?: string;
  code?: string;
  fields?: Record<string, string>;
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: Record<string, string>;

  constructor(status: number, code: string, message: string, fields: Record<string, string> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

export class NetworkError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "NetworkError";
  }
}

export type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  query?: Record<string, string | number | undefined | null>;
  auth?: boolean;
  signal?: AbortSignal;
};

function buildUrl(path: string, query?: RequestOptions["query"]): string {
  if (!API_BASE_URL) {
    throw new NetworkError("L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const params: string[] = [];
  if (query) {
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined && value !== null && value !== "") {
        params.push(`${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`);
      }
    }
  }
  return `${API_BASE_URL}${path}${params.length ? `?${params.join("&")}` : ""}`;
}

async function parseError(response: Response): Promise<ApiError> {
  let payload: ErrorPayload | null = null;
  try {
    const contentType = response.headers.get("content-type") ?? "";
    if (contentType.includes("application/json")) {
      payload = (await response.json()) as ErrorPayload;
    }
  } catch {
    payload = null;
  }
  const fallback =
    response.status === 429
      ? "Trop de tentatives. Patientez un instant."
      : response.status >= 500
        ? "Le serveur a rencontré un problème. Réessayez."
        : `Erreur ${response.status}`;
  return new ApiError(
    response.status,
    payload?.code ?? (response.status >= 500 ? "internal" : "error"),
    payload?.error ?? fallback,
    payload?.fields ?? {}
  );
}

async function send(path: string, options: RequestOptions, accessToken: string | null): Promise<Response> {
  const isFormData = typeof FormData !== "undefined" && options.body instanceof FormData;
  const headers: Record<string, string> = { Accept: "application/json" };
  if (accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }
  let body: BodyInit | undefined;
  if (options.body !== undefined) {
    if (isFormData) {
      body = options.body as FormData;
    } else {
      headers["Content-Type"] = "application/json";
      body = JSON.stringify(options.body);
    }
  }

  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), isFormData ? UPLOAD_TIMEOUT_MS : REQUEST_TIMEOUT_MS);
  const abortFromCaller = () => controller.abort();
  options.signal?.addEventListener("abort", abortFromCaller, { once: true });

  try {
    return await fetch(buildUrl(path, options.query), {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if (options.signal?.aborted) {
      throw error;
    }
    const message =
      (error as { name?: string }).name === "AbortError"
        ? "La requête a expiré. Réessayez."
        : networkHint();
    showToast(message, "error");
    throw new NetworkError(message);
  } finally {
    clearTimeout(timeoutId);
    options.signal?.removeEventListener("abort", abortFromCaller);
  }
}

let refreshInFlight: Promise<string | null> | null = null;

/** Exchanges the refresh token once, even if many requests hit 401 at the same time. */
export function refreshAccessToken(): Promise<string | null> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const tokens = getTokens();
      if (!tokens?.refreshToken) {
        return null;
      }
      try {
        const response = await send(
          "/auth/refresh",
          { method: "POST", body: { refreshToken: tokens.refreshToken } },
          null
        );
        if (!response.ok) {
          if (response.status === 401 || response.status === 400) {
            await setTokens(null);
          }
          return null;
        }
        const session = (await response.json()) as AuthResponse;
        await setTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
        return session.accessToken;
      } catch {
        return null;
      }
    })().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

async function readBody<T>(response: Response): Promise<T> {
  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export async function apiRequest<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  const useAuth = options.auth !== false;
  let response = await send(path, options, useAuth ? (getTokens()?.accessToken ?? null) : null);

  if (response.status === 401 && useAuth) {
    const nextToken = await refreshAccessToken();
    if (!nextToken) {
      await setTokens(null);
      throw new ApiError(401, "unauthorized", "Votre session a expiré. Reconnectez-vous.");
    }
    response = await send(path, options, nextToken);
  }

  if (!response.ok) {
    const error = await parseError(response);
    if (response.status >= 500) {
      showToast(error.message, "error");
    }
    throw error;
  }
  return readBody<T>(response);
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

export function fieldErrors(error: unknown): Record<string, string> {
  return error instanceof ApiError ? error.fields : {};
}
