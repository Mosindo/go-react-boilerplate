import { API_BASE_URL } from "../config";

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

export const NETWORK_ERROR_MESSAGE = "Connexion impossible. Vérifiez votre réseau et réessayez.";

type SessionBridge = {
  getAccessToken: () => string | null;
  /** Refreshes the session; resolves to the new access token or null when the session is over. */
  refresh: () => Promise<string | null>;
};

let bridge: SessionBridge | null = null;
let refreshInFlight: Promise<string | null> | null = null;

/** Wired by the AuthProvider so every request carries and renews the session. */
export function setSessionBridge(next: SessionBridge | null): void {
  bridge = next;
}

function refreshOnce(): Promise<string | null> {
  if (!bridge) {
    return Promise.resolve(null);
  }
  if (!refreshInFlight) {
    refreshInFlight = bridge.refresh().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

export function apiUrl(path: string): string {
  if (!API_BASE_URL) {
    throw new ApiError(0, "missing_api_url", "URL de l'API non configurée (EXPO_PUBLIC_API_URL).");
  }
  return `${API_BASE_URL}${path}`;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

async function send(path: string, options: RequestOptions, token: string | null): Promise<Response> {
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

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const forwardAbort = () => controller.abort();
  options.signal?.addEventListener("abort", forwardAbort, { once: true });
  try {
    return await fetch(apiUrl(path), { method: options.method ?? "GET", headers, body, signal: controller.signal });
  } catch (error) {
    if (error instanceof ApiError) {
      throw error;
    }
    if (options.signal?.aborted) {
      throw error;
    }
    throw new ApiError(0, "network_error", NETWORK_ERROR_MESSAGE);
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", forwardAbort);
  }
}

async function parseError(response: Response): Promise<ApiError> {
  let code = "http_error";
  let message = `Erreur ${response.status}`;
  try {
    const data = (await response.json()) as { error?: string; code?: string };
    code = data.code ?? code;
    message = data.error ?? message;
  } catch {
    // Non-JSON error body.
  }
  if (response.status === 429) {
    message = "Trop de tentatives. Patientez un instant avant de réessayer.";
  }
  return new ApiError(response.status, code, message);
}

/**
 * Single entry point for REST calls. Authenticated requests transparently
 * refresh an expired access token once, then retry.
 */
export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const useAuth = options.auth !== false;
  let token = useAuth ? (bridge?.getAccessToken() ?? null) : null;
  let response = await send(path, options, token);

  if (response.status === 401 && useAuth && token) {
    token = await refreshOnce();
    if (token) {
      response = await send(path, options, token);
    }
  }

  if (!response.ok) {
    throw await parseError(response);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return fallback;
}

export function resolveMediaUrl(url: string): string {
  return url.startsWith("http") ? url : `${API_BASE_URL}${url}`;
}
