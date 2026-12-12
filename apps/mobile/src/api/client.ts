import { Platform } from "react-native";
import { clearTokens, peekTokens, saveTokens } from "../store/tokenStore";
import type { AuthResponse } from "./types";

type ApiErrorPayload = {
  error?: string;
  code?: string;
};

const REQUEST_TIMEOUT_MS = 15_000;

function normalizeBaseUrl(value: string): string {
  return value.replace(/\/+$/, "");
}

function resolveApiBaseUrl(): string {
  const explicitBaseUrl = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicitBaseUrl) {
    return normalizeBaseUrl(explicitBaseUrl);
  }
  if (__DEV__) {
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

export class ApiError extends Error {
  public readonly status: number;
  public readonly code: string;
  public readonly data: unknown;

  constructor(status: number, code: string, message: string, data: unknown = null) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.data = data;
  }
}

export function isApiError(error: unknown, code?: string): error is ApiError {
  return error instanceof ApiError && (code === undefined || error.code === code);
}

export function errorMessage(error: unknown, fallback = "Something went wrong. Please try again."): string {
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return fallback;
}

/** Resolves a relative API path (such as a signed photo URL) against the API base URL. */
export function resolveApiUrl(path: string): string {
  if (/^https?:\/\//i.test(path)) {
    return path;
  }
  return `${API_BASE_URL}${path.startsWith("/") ? "" : "/"}${path}`;
}

type SessionExpiredListener = () => void;
const sessionExpiredListeners = new Set<SessionExpiredListener>();

export function onSessionExpired(listener: SessionExpiredListener): () => void {
  sessionExpiredListeners.add(listener);
  return () => {
    sessionExpiredListeners.delete(listener);
  };
}

function requireBaseUrl(): string {
  if (!API_BASE_URL) {
    throw new ApiError(0, "config_error", "The API URL is not configured. Set EXPO_PUBLIC_API_URL for this build.");
  }
  return API_BASE_URL;
}

function networkHint(): string {
  if (process.env.EXPO_PUBLIC_API_URL || Platform.OS === "web") {
    return "We couldn't reach Lueur. Check your connection and try again.";
  }
  return "We couldn't reach the API. Physical devices need EXPO_PUBLIC_API_URL set to your computer's LAN IP.";
}

async function parseBody(response: Response): Promise<unknown> {
  const text = await response.text();
  if (!text) {
    return undefined;
  }
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return text;
  }
}

async function rawFetch(path: string, init: RequestInit, accessToken: string | null): Promise<Response> {
  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  const headers = new Headers(init.headers);
  headers.set("Accept", "application/json");
  if (init.body !== undefined && init.body !== null && !(init.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  if (accessToken) {
    headers.set("Authorization", `Bearer ${accessToken}`);
  }
  try {
    return await fetch(`${requireBaseUrl()}${path}`, { ...init, headers, signal: controller.signal });
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    if ((error as { name?: string }).name === "AbortError") {
      throw new ApiError(0, "timeout", "The request took too long. Please try again.");
    }
    throw new ApiError(0, "network_error", networkHint());
  } finally {
    clearTimeout(timeoutId);
  }
}

let refreshInFlight: Promise<boolean> | null = null;

/** Rotates the refresh token once, sharing the result between concurrent callers. */
function refreshAccessToken(): Promise<boolean> {
  if (refreshInFlight) {
    return refreshInFlight;
  }
  refreshInFlight = (async () => {
    const tokens = peekTokens();
    if (!tokens?.refreshToken) {
      return false;
    }
    try {
      const response = await rawFetch(
        "/auth/refresh",
        { method: "POST", body: JSON.stringify({ refreshToken: tokens.refreshToken }) },
        null
      );
      if (!response.ok) {
        return false;
      }
      const session = (await parseBody(response)) as AuthResponse;
      await saveTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
      return true;
    } catch {
      return false;
    }
  })();
  void refreshInFlight.finally(() => {
    refreshInFlight = null;
  });
  return refreshInFlight;
}

type RequestOptions = RequestInit & {
  /** Skip bearer token injection and automatic refresh (auth endpoints). */
  anonymous?: boolean;
};

export async function apiRequest<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  const { anonymous = false, ...init } = options;
  let response = await rawFetch(path, init, anonymous ? null : peekTokens()?.accessToken ?? null);

  if (response.status === 401 && !anonymous && peekTokens()) {
    const refreshed = await refreshAccessToken();
    if (refreshed) {
      response = await rawFetch(path, init, peekTokens()?.accessToken ?? null);
    } else {
      await clearTokens();
      sessionExpiredListeners.forEach((listener) => listener());
    }
  }

  const data = await parseBody(response);
  if (!response.ok) {
    const payload = (data ?? {}) as ApiErrorPayload;
    const message =
      typeof payload.error === "string" && payload.error
        ? payload.error
        : response.status === 401
          ? "Your session has ended. Please sign in again."
          : `Request failed (${response.status}).`;
    throw new ApiError(response.status, payload.code ?? "http_error", message, data);
  }
  return data as T;
}

export function jsonBody(value: unknown): string {
  return JSON.stringify(value);
}
