import { Platform } from "react-native";
import { clearTokens, getTokens, saveTokens } from "../store/tokenStore";

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Android emulators reach the host through 10.0.2.2. Physical phones need
    // EXPO_PUBLIC_API_URL=http://<LAN_IP>:18080 (see README).
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();
const REQUEST_TIMEOUT_MS = 15_000;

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

type SessionListener = () => void;
const sessionExpiredListeners = new Set<SessionListener>();

/** Called when the refresh token is rejected: the user must sign in again. */
export function onSessionExpired(listener: SessionListener): () => void {
  sessionExpiredListeners.add(listener);
  return () => sessionExpiredListeners.delete(listener);
}

export function mediaUrl(path: string | null | undefined): string | undefined {
  if (!path) {
    return undefined;
  }
  return path.startsWith("http") ? path : `${API_BASE_URL}${path}`;
}

export function websocketUrl(path: string): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}${path}`;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  signal?: AbortSignal;
  /** Send the access token (default true). */
  auth?: boolean;
};

let refreshInFlight: Promise<boolean> | null = null;

/** Rotates the token pair once, even if many requests hit a 401 together. */
export function refreshSession(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const tokens = await getTokens();
      if (!tokens?.refreshToken) {
        return false;
      }
      try {
        const res = await fetchWithTimeout(`${API_BASE_URL}/auth/refresh`, {
          method: "POST",
          headers: { "Content-Type": "application/json", Accept: "application/json" },
          body: JSON.stringify({ refreshToken: tokens.refreshToken })
        });
        if (!res.ok) {
          if (res.status === 401) {
            await clearTokens();
            sessionExpiredListeners.forEach((l) => l());
          }
          return false;
        }
        const data = (await res.json()) as { accessToken: string; refreshToken: string };
        await saveTokens({ accessToken: data.accessToken, refreshToken: data.refreshToken });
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

async function fetchWithTimeout(url: string, init: RequestInit, external?: AbortSignal): Promise<Response> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  const onAbort = () => controller.abort();
  external?.addEventListener("abort", onAbort, { once: true });
  try {
    return await fetch(url, { ...init, signal: controller.signal });
  } catch (err) {
    if ((err as { name?: string }).name === "AbortError") {
      if (external?.aborted) {
        throw err;
      }
      throw new ApiError(0, "timeout", "Le serveur met trop de temps à répondre. Réessayez.");
    }
    throw new ApiError(0, "network", "Connexion impossible. Vérifiez votre réseau et réessayez.");
  } finally {
    clearTimeout(timeout);
    external?.removeEventListener("abort", onAbort);
  }
}

async function send(path: string, options: RequestOptions): Promise<Response> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "config", "L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.body instanceof FormData) {
    body = options.body;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (options.auth !== false) {
    const tokens = await getTokens();
    if (tokens?.accessToken) {
      headers.Authorization = `Bearer ${tokens.accessToken}`;
    }
  }
  return fetchWithTimeout(`${API_BASE_URL}${path}`, { method: options.method ?? "GET", headers, body }, options.signal);
}

// Stable API error codes → French copy.
const FRIENDLY_MESSAGES: Record<string, string> = {
  rate_limited: "Doucement ! Trop de tentatives, réessayez dans un instant.",
  internal_error: "Une erreur est survenue. Réessayez.",
  unauthorized: "Votre session a expiré. Reconnectez-vous.",
  invalid_request: "Certaines informations sont invalides.",
  email_taken: "Un compte existe déjà avec cet email.",
  invalid_credentials: "Email ou mot de passe incorrect.",
  weak_password: "Le mot de passe doit faire 8 caractères et contenir une lettre et un chiffre.",
  invalid_email: "Adresse email invalide.",
  invalid_code: "Code invalide ou expiré.",
  profile_not_found: "Profil introuvable.",
  invalid_first_name: "Prénom invalide (lettres uniquement, 40 max).",
  invalid_birthdate: "Date de naissance invalide.",
  underage: "Meetsme est réservé aux personnes majeures.",
  birthdate_locked: "La date de naissance ne peut pas être modifiée.",
  invalid_gender: "Genre invalide.",
  text_too_long: "Un des champs est trop long.",
  invalid_interests: "Centres d'intérêt invalides (10 maximum).",
  invalid_preferences: "Préférences invalides.",
  invalid_location: "Position invalide.",
  profile_required: "Complétez d'abord votre profil.",
  photo_limit: "Vous pouvez ajouter jusqu'à 6 photos.",
  photo_not_found: "Photo introuvable.",
  invalid_order: "Ordre des photos invalide.",
  missing_file: "Aucune image reçue.",
  file_too_large: "Image trop lourde (10 Mo maximum).",
  unsupported_type: "Seules les images JPEG et PNG sont acceptées.",
  invalid_image: "Ce fichier n'est pas une image valide.",
  image_too_big: "Image trop grande.",
  image_too_small: "Image trop petite (200×200 minimum).",
  profile_incomplete: "Complétez votre profil (infos, préférences et au moins une photo).",
  profile_unavailable: "Ce profil n'est plus disponible.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  match_not_found: "Ce match n'existe plus.",
  conversation_not_found: "Cette conversation n'existe plus.",
  empty_message: "Le message est vide.",
  message_too_long: "Message trop long (2000 caractères maximum).",
  self_action: "Action impossible sur votre propre profil.",
  user_not_found: "Utilisateur introuvable.",
  invalid_reason: "Motif de signalement invalide.",
  details_too_long: "Détails trop longs (1000 caractères maximum).",
  already_reported: "Vous avez déjà signalé cette personne.",
  not_blocked: "Cette personne n'est pas bloquée."
};

async function toApiError(res: Response): Promise<ApiError> {
  let code = "http_error";
  let message = `Erreur ${res.status}`;
  try {
    const data = (await res.json()) as { error?: string; code?: string };
    code = data.code ?? code;
    message = data.error ?? message;
  } catch {
    // Non-JSON error body.
  }
  return new ApiError(res.status, code, FRIENDLY_MESSAGES[code] ?? message);
}

/** Typed JSON request with transparent access-token refresh. */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  let res = await send(path, options);
  if (res.status === 401 && options.auth !== false) {
    if (await refreshSession()) {
      res = await send(path, options);
    }
  }
  if (!res.ok) {
    throw await toApiError(res);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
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
