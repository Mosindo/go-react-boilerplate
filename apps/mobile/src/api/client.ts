import { API_URL } from "../config";
import { getTokens, refreshAccessToken } from "./session";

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

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  timeoutMs?: number;
  signal?: AbortSignal;
};

async function send(path: string, opts: RequestOptions, token: string | null): Promise<Response> {
  if (!API_URL) {
    throw new ApiError(0, "not_configured", "EXPO_PUBLIC_API_URL n'est pas configurée.");
  }
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), opts.timeoutMs ?? 15_000);
  opts.signal?.addEventListener("abort", () => controller.abort(), { once: true });

  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (opts.form) {
    body = opts.form;
  } else if (opts.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(opts.body);
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  try {
    return await fetch(`${API_URL}${path}`, { method: opts.method ?? "GET", headers, body, signal: controller.signal });
  } catch (err) {
    if ((err as { name?: string }).name === "AbortError") {
      throw new ApiError(0, "timeout", "Le serveur met trop de temps à répondre.");
    }
    throw new ApiError(0, "network", "Connexion impossible. Vérifiez votre réseau.");
  } finally {
    clearTimeout(timeout);
  }
}

async function toError(res: Response): Promise<ApiError> {
  let code = "http_" + res.status;
  let message = `Erreur ${res.status}`;
  try {
    const data = (await res.json()) as { code?: string; error?: string };
    code = data.code ?? code;
    message = data.error ?? message;
  } catch {
    // Non-JSON error body: keep defaults.
  }
  return new ApiError(res.status, code, message);
}

/**
 * The single entry point for HTTP calls. Authenticated requests transparently
 * refresh an expired access token once and retry.
 */
export async function api<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const auth = opts.auth ?? true;
  let res = await send(path, opts, auth ? (getTokens()?.accessToken ?? null) : null);

  if (res.status === 401 && auth && getTokens()) {
    const fresh = await refreshAccessToken();
    if (!fresh) {
      throw new ApiError(401, "session_expired", "Votre session a expiré. Reconnectez-vous.");
    }
    res = await send(path, opts, fresh);
  }
  if (!res.ok) {
    throw await toError(res);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}
