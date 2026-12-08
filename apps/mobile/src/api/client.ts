import { Platform } from "react-native";

export type ApiErrorBody = { error?: string; code?: string };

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

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Android emulators reach the host through 10.0.2.2. Physical devices need
    // EXPO_PUBLIC_API_URL=http://<LAN_IP>:18080 (never localhost).
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

/** Turns a relative media path returned by the API into an absolute URL. */
export function mediaUrl(path: string | null | undefined): string | undefined {
  if (!path) {
    return undefined;
  }
  return /^https?:\/\//.test(path) ? path : `${API_BASE_URL}${path}`;
}

type SessionBridge = {
  getAccessToken: () => string | null;
  refresh: () => Promise<boolean>;
  onUnauthorized: () => void;
};

let bridge: SessionBridge | null = null;
let refreshInFlight: Promise<boolean> | null = null;

/** Wires the client to the auth layer (token source, refresh, sign-out). */
export function configureSession(next: SessionBridge | null): void {
  bridge = next;
}

function refreshOnce(): Promise<boolean> {
  if (!bridge) {
    return Promise.resolve(false);
  }
  if (!refreshInFlight) {
    refreshInFlight = bridge.refresh().finally(() => {
      refreshInFlight = null;
    });
  }
  return refreshInFlight;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

async function send(path: string, options: RequestOptions): Promise<Response> {
  if (!API_BASE_URL) {
    throw new NetworkError("The API URL is not configured. Set EXPO_PUBLIC_API_URL for this build.");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (options.auth !== false) {
    const token = bridge?.getAccessToken();
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const forwardAbort = () => controller.abort();
  options.signal?.addEventListener("abort", forwardAbort, { once: true });
  try {
    return await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      throw new NetworkError(options.signal?.aborted ? "Request cancelled." : "The server took too long to respond.");
    }
    throw new NetworkError("Cannot reach the server. Check your connection and try again.");
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", forwardAbort);
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  let payload: ApiErrorBody | null = null;
  try {
    payload = (await response.json()) as ApiErrorBody;
  } catch {
    payload = null;
  }
  const fallback =
    response.status === 429
      ? "You're going a bit fast. Please wait a moment."
      : response.status >= 500
        ? "Something went wrong on our side. Please try again."
        : `Request failed (${response.status}).`;
  return new ApiError(response.status, payload?.code ?? "unknown", payload?.error ?? fallback);
}

/**
 * Performs an API call. Authenticated calls transparently refresh an expired
 * access token once, then retry; a definitive 401 signs the user out.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  let response = await send(path, options);
  if (response.status === 401 && options.auth !== false && bridge) {
    const refreshed = await refreshOnce();
    if (refreshed) {
      response = await send(path, options);
    }
    if (response.status === 401) {
      bridge?.onUnauthorized();
    }
  }
  if (!response.ok) {
    throw await toApiError(response);
  }
  if (response.status === 204) {
    return undefined as T;
  }
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

/** Human readable message for any error thrown by the API layer. */
export function errorMessage(error: unknown, fallback = "Something went wrong."): string {
  if (error instanceof ApiError || error instanceof NetworkError) {
    return error.message;
  }
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return fallback;
}
