import { Platform } from "react-native";
import { clearTokens, getTokens, saveTokens, type AuthTokens } from "../store/tokenStore";

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Emulators only. Physical phones must set EXPO_PUBLIC_API_URL to the LAN IP.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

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

/** Human-readable message for any error thrown by the API layer. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue. Réessaie."): string {
  if (error instanceof ApiError) {
    return friendlyMessages[error.code] ?? fallback;
  }
  if (error instanceof Error && error.message === NETWORK_ERROR) {
    return "Connexion impossible. Vérifie ta connexion internet.";
  }
  if (error instanceof Error && error.message === TIMEOUT_ERROR) {
    return "Le serveur met trop de temps à répondre. Réessaie.";
  }
  return fallback;
}

const friendlyMessages: Record<string, string> = {
  invalid_credentials: "Email ou mot de passe incorrect.",
  email_taken: "Un compte existe déjà avec cet email.",
  invalid_email: "Adresse email invalide.",
  weak_password: "Le mot de passe doit contenir 8 caractères, dont une lettre et un chiffre.",
  invalid_password: "Mot de passe incorrect.",
  invalid_reset_code: "Code invalide ou expiré.",
  rate_limited: "Trop de tentatives. Patiente un instant.",
  underage: "Lueur est réservée aux personnes majeures.",
  birthdate_locked: "La date de naissance ne peut plus être modifiée.",
  validation_error: "Certaines informations ne sont pas valides.",
  profile_required: "Crée d'abord ton profil.",
  profile_incomplete: "Complète ton profil pour continuer.",
  unsupported_media_type: "Format non supporté. Choisis une photo JPEG ou PNG.",
  image_too_large: "Photo trop lourde (10 Mo maximum).",
  image_too_small: "Photo trop petite (200 × 200 px minimum).",
  invalid_image: "Ce fichier n'est pas une image valide.",
  photo_limit: "Tu peux ajouter jusqu'à 6 photos.",
  last_photo: "Ton profil doit garder au moins une photo. Remplace-la plutôt.",
  profile_not_found: "Ce profil n'est plus disponible.",
  conversation_not_found: "Cette conversation n'est plus disponible.",
  match_not_found: "Ce match n'existe plus.",
  already_reported: "Tu as déjà signalé ce profil. Notre équipe va l'examiner.",
  unauthorized: "Ta session a expiré. Reconnecte-toi.",
  internal_error: "Le serveur a rencontré un problème. Réessaie."
};

const NETWORK_ERROR = "network_error";
const TIMEOUT_ERROR = "timeout";
const REQUEST_TIMEOUT_MS = 15_000;

let onSessionExpired: (() => void) | null = null;

/** Registers the callback invoked when the refresh token is no longer valid. */
export function setSessionExpiredHandler(handler: (() => void) | null): void {
  onSessionExpired = handler;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  /** Raw multipart body; Content-Type is left to the runtime. */
  formData?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
};

let refreshing: Promise<AuthTokens | null> | null = null;

async function refreshTokens(): Promise<AuthTokens | null> {
  if (!refreshing) {
    refreshing = (async () => {
      const current = await getTokens();
      if (!current?.refreshToken) {
        return null;
      }
      try {
        const session = await send<AuthSession>("/auth/refresh", { method: "POST", body: { refreshToken: current.refreshToken }, auth: false });
        const next = { accessToken: session.accessToken, refreshToken: session.refreshToken };
        await saveTokens(next);
        return next;
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          await clearTokens();
          onSessionExpired?.();
        }
        return null;
      }
    })().finally(() => {
      refreshing = null;
    });
  }
  return refreshing;
}

type AuthSession = { accessToken: string; refreshToken: string };

async function send<T>(path: string, options: RequestOptions, accessToken?: string): Promise<T> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "config", "EXPO_PUBLIC_API_URL is not configured for this build");
  }
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  options.signal?.addEventListener("abort", () => controller.abort(), { once: true });

  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.formData) {
    body = options.formData;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, { method: options.method ?? "GET", headers, body, signal: controller.signal });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      throw new Error(options.signal?.aborted ? "aborted" : TIMEOUT_ERROR);
    }
    throw new Error(NETWORK_ERROR);
  } finally {
    clearTimeout(timeout);
  }

  const text = await response.text();
  let payload: unknown = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = null;
    }
  }
  if (!response.ok) {
    const data = (payload ?? {}) as { error?: string; code?: string };
    throw new ApiError(response.status, data.code ?? `http_${response.status}`, data.error ?? `Request failed (${response.status})`);
  }
  return payload as T;
}

/**
 * Performs an API call. Authenticated calls transparently refresh an expired
 * access token once (single-flight) and retry.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const useAuth = options.auth !== false;
  const tokens = useAuth ? await getTokens() : null;
  try {
    return await send<T>(path, options, tokens?.accessToken);
  } catch (error) {
    if (useAuth && error instanceof ApiError && error.status === 401 && tokens) {
      const next = await refreshTokens();
      if (next) {
        return send<T>(path, options, next.accessToken);
      }
    }
    throw error;
  }
}

/** Absolute URL for a relative media path returned by the API. */
export function mediaUrl(path: string): string {
  return path.startsWith("http") ? path : `${API_BASE_URL}${path}`;
}

export function realtimeUrl(ticket: string): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}/realtime?ticket=${encodeURIComponent(ticket)}`;
}
