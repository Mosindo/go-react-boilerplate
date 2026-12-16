import { Platform } from "react-native";
import { getSession, setSession } from "./session";
import type { AuthResponse } from "./types";

const REQUEST_TIMEOUT_MS = 15_000;

function resolveBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) {
    return explicit.replace(/\/+$/, "");
  }
  if (__DEV__) {
    // Android emulators reach the host machine through 10.0.2.2.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveBaseUrl();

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

/** Absolute URL for API-relative resources such as signed photo URLs. */
export function resolveUrl(path: string): string {
  if (/^https?:\/\//.test(path)) {
    return path;
  }
  return `${API_BASE_URL}${path}`;
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
};

let refreshInFlight: Promise<boolean> | null = null;

/** Rotates the refresh token once, even when many requests hit a 401 together. */
async function refreshTokens(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      const session = getSession();
      if (!session) {
        return false;
      }
      try {
        const res = await rawFetch("/auth/refresh", { method: "POST", body: { refreshToken: session.refreshToken }, auth: false });
        if (!res.ok) {
          if (res.status === 401) {
            await setSession(null);
          }
          return false;
        }
        const data = (await res.json()) as AuthResponse;
        await setSession({ accessToken: data.accessToken, refreshToken: data.refreshToken });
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

async function rawFetch(path: string, options: RequestOptions): Promise<Response> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "config", "L'URL de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  const session = getSession();
  if (options.auth !== false && session) {
    headers.Authorization = `Bearer ${session.accessToken}`;
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  options.signal?.addEventListener("abort", () => controller.abort(), { once: true });
  try {
    return await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      throw new ApiError(0, "timeout", "Le serveur met trop de temps à répondre. Réessayez.");
    }
    throw new ApiError(0, "network", "Connexion impossible. Vérifiez votre réseau et réessayez.");
  } finally {
    clearTimeout(timeout);
  }
}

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
  return new ApiError(res.status, code, message);
}

/**
 * The single entry point for HTTP calls. UI code never calls fetch directly.
 * Expired access tokens are refreshed transparently and the call is retried.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  let res = await rawFetch(path, options);
  if (res.status === 401 && options.auth !== false && getSession()) {
    if (await refreshTokens()) {
      res = await rawFetch(path, options);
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

/** Human readable message for any thrown error. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError) {
    return translateApiError(error) ?? error.message;
  }
  return fallback;
}

const translations: Record<string, string> = {
  invalid_credentials: "Email ou mot de passe incorrect.",
  email_exists: "Un compte existe déjà avec cet email.",
  invalid_email: "Adresse email invalide.",
  weak_password: "Le mot de passe doit contenir 8 caractères minimum, dont une lettre et un chiffre.",
  invalid_code: "Code invalide ou expiré.",
  rate_limited: "Trop de tentatives. Patientez quelques minutes.",
  underage: "Meetsme est réservé aux personnes majeures (18 ans et plus).",
  profile_incomplete: "Complétez votre profil avec au moins une photo pour continuer.",
  last_photo: "Gardez au moins une photo sur votre profil (vous pouvez la remplacer).",
  too_many_photos: "Vous pouvez ajouter jusqu'à 6 photos.",
  unsupported_type: "Format non pris en charge. Utilisez une photo JPEG, PNG ou WebP.",
  image_too_small: "Photo trop petite (200×200 pixels minimum).",
  image_too_large: "Photo trop grande.",
  file_too_large: "Photo trop lourde.",
  invalid_image: "Ce fichier n'est pas une image valide.",
  not_found: "Ce contenu n'est plus disponible.",
  unauthorized: "Votre session a expiré. Reconnectez-vous.",
  internal: "Le serveur a rencontré un problème. Réessayez plus tard."
};

function translateApiError(error: ApiError): string | undefined {
  if (error.code === "validation_error") {
    return validationMessages[error.message];
  }
  return translations[error.code];
}

const validationMessages: Record<string, string> = {
  "first name must be 1-40 letters": "Le prénom doit contenir uniquement des lettres (40 max).",
  "birthdate must be a valid YYYY-MM-DD date": "Date de naissance invalide.",
  "birthdate cannot be changed": "La date de naissance ne peut pas être modifiée.",
  "bio must be at most 500 characters": "La bio est limitée à 500 caractères.",
  "choose up to 10 valid interests": "Choisissez au maximum 10 centres d'intérêt.",
  "choose at least one valid gender to meet": "Choisissez au moins un genre à rencontrer.",
  "age range must be between 18 and 99": "La tranche d'âge doit être comprise entre 18 et 99 ans.",
  "distance must be between 1 and 500 km": "La distance doit être comprise entre 1 et 500 km.",
  "invalid coordinates": "Position invalide."
};
