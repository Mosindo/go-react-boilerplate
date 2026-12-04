import { Platform } from "react-native";

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Android emulators reach the host through 10.0.2.2. Physical devices
    // must set EXPO_PUBLIC_API_URL to the computer's LAN IP.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

/** Absolute URL for a path returned by the API (e.g. signed photo URLs). */
export function apiUrl(path: string): string {
  if (!path || /^https?:\/\//.test(path)) {
    return path;
  }
  return `${API_BASE_URL}${path}`;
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

export function isApiError(error: unknown, code?: string): error is ApiError {
  return error instanceof ApiError && (code === undefined || error.code === code);
}

/** User-facing message for any error. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue. Réessayez."): string {
  if (error instanceof ApiError) {
    return error.message || fallback;
  }
  if (error instanceof Error && error.name === "NetworkError") {
    return error.message;
  }
  return fallback;
}

type SessionBridge = {
  getAccessToken: () => string | null;
  /** Refreshes the session; resolves to the new access token or null. */
  refresh: () => Promise<string | null>;
};

let session: SessionBridge = {
  getAccessToken: () => null,
  refresh: async () => null
};

/** Wires the auth layer into the HTTP client (called once by AuthProvider). */
export function configureSession(bridge: SessionBridge) {
  session = bridge;
}

export type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

function networkError(): Error {
  const error = new Error(
    API_BASE_URL
      ? "Connexion impossible. Vérifiez votre réseau et réessayez."
      : "URL de l'API non configurée (EXPO_PUBLIC_API_URL)."
  );
  error.name = "NetworkError";
  return error;
}

async function send(path: string, options: RequestOptions, token: string | null): Promise<Response> {
  if (!API_BASE_URL) {
    throw networkError();
  }
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const onAbort = () => controller.abort();
  options.signal?.addEventListener("abort", onAbort, { once: true });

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
    if (options.signal?.aborted) {
      throw error;
    }
    throw networkError();
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", onAbort);
  }
}

async function parse<T>(response: Response): Promise<T> {
  const text = await response.text();
  let payload: unknown = undefined;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = undefined;
    }
  }
  if (!response.ok) {
    const data = (payload ?? {}) as { error?: string; code?: string };
    const message =
      data.error ??
      (response.status === 429 ? "Trop de tentatives. Patientez un instant." : `Erreur ${response.status}`);
    throw new ApiError(response.status, data.code ?? `http_${response.status}`, message);
  }
  return payload as T;
}

/**
 * Performs an API call. Authenticated calls transparently refresh an expired
 * access token once and retry.
 */
export async function apiRequest<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  const auth = options.auth ?? true;
  let token = auth ? session.getAccessToken() : null;
  let response = await send(path, options, token);

  if (auth && response.status === 401) {
    token = await session.refresh();
    if (token) {
      response = await send(path, options, token);
    }
  }
  return parse<T>(response);
}
