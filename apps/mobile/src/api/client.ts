import { Platform } from "react-native";
import { clearSession, getSession, setSession } from "../state/session";
import type { AuthResponse } from "./types";

function resolveApiBaseUrl(): string {
  const explicit = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicit) return explicit.replace(/\/+$/, "");
  if (__DEV__) {
    // Android emulators reach the host through 10.0.2.2. Physical devices
    // must set EXPO_PUBLIC_API_URL to the computer's LAN IP.
    return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

/** Turns the relative signed media paths returned by the API into URLs. */
export function resolveMediaUrl(path: string): string {
  if (!path) return path;
  if (/^(https?:|data:|blob:|file:)/.test(path)) return path;
  return `${API_BASE_URL}${path}`;
}

export class ApiError extends Error {
  status: number;
  code: string;
  field?: string;

  constructor(status: number, code: string, message: string, field?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

export class NetworkError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "NetworkError";
  }
}

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  form?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

let refreshInFlight: Promise<boolean> | null = null;

/** Exchanges the refresh token once, even if many requests hit a 401 together. */
export function refreshAccessToken(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  const session = getSession();
  if (!session) return Promise.resolve(false);

  refreshInFlight = (async () => {
    try {
      const response = await fetch(`${API_BASE_URL}/auth/refresh`, {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ refreshToken: session.refreshToken })
      });
      if (!response.ok) {
        if (response.status === 401) await clearSession("expired");
        return false;
      }
      const data = (await response.json()) as AuthResponse;
      await setSession({ accessToken: data.accessToken, refreshToken: data.refreshToken, user: data.user });
      return true;
    } catch {
      return false;
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}

async function send(path: string, options: RequestOptions): Promise<Response> {
  if (!API_BASE_URL) {
    throw new NetworkError("L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  const token = options.auth === false ? null : getSession()?.accessToken;
  if (token) headers.Authorization = `Bearer ${token}`;

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  const forwardAbort = () => controller.abort();
  options.signal?.addEventListener("abort", forwardAbort, { once: true });
  try {
    return await fetch(`${API_BASE_URL}${path}`, { method: options.method ?? "GET", headers, body, signal: controller.signal });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      throw new NetworkError(options.signal?.aborted ? "Requête annulée." : "Le serveur met trop de temps à répondre.");
    }
    throw new NetworkError("Connexion impossible. Vérifiez votre réseau.");
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", forwardAbort);
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  let payload: { error?: string; code?: string; field?: string } = {};
  try {
    payload = (await response.json()) as typeof payload;
  } catch {
    // Non-JSON error body.
  }
  return new ApiError(response.status, payload.code ?? "http_error", payload.error ?? `Erreur ${response.status}`, payload.field);
}

/**
 * Single entry point for REST calls. UI code never calls fetch directly.
 * Expired access tokens are refreshed transparently and the request retried.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  let response = await send(path, options);
  if (response.status === 401 && options.auth !== false && getSession()) {
    const refreshed = await refreshAccessToken();
    if (refreshed) response = await send(path, options);
  }
  if (!response.ok) throw await toApiError(response);
  if (response.status === 204) return undefined as T;
  const text = await response.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

/** Human friendly message for any error thrown by the API layer. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError) return translateApiError(error) ?? error.message;
  if (error instanceof NetworkError) return error.message;
  return fallback;
}

const translations: Record<string, string> = {
  invalid_credentials: "E-mail ou mot de passe incorrect.",
  email_exists: "Un compte existe déjà avec cet e-mail.",
  weak_password: "Le mot de passe doit contenir au moins 8 caractères, dont une lettre et un chiffre.",
  invalid_email: "Adresse e-mail invalide.",
  rate_limited: "Trop de tentatives. Patientez un peu avant de réessayer.",
  invalid_reset_code: "Code invalide ou expiré.",
  recovery_unavailable: "La récupération de compte est momentanément indisponible.",
  profile_incomplete: "Complétez votre profil pour découvrir des personnes.",
  profile_unavailable: "Ce profil n'est plus disponible.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  invalid_image: "Image refusée : utilisez une photo JPEG ou PNG d'au moins 200 px.",
  file_too_large: "Photo trop lourde (10 Mo maximum).",
  photo_limit: "Vous pouvez ajouter jusqu'à 6 photos.",
  invalid_message: "Le message doit contenir entre 1 et 2000 caractères.",
  not_found: "Élément introuvable.",
  internal_error: "Le serveur a rencontré un problème. Réessayez plus tard."
};

const fieldTranslations: Record<string, string> = {
  firstName: "Le prénom doit contenir uniquement des lettres (40 max).",
  birthdate: "Vous devez avoir au moins 18 ans.",
  gender: "Choix invalide.",
  bio: "La bio est limitée à 500 caractères.",
  interestIds: "Choisissez au maximum 10 centres d'intérêt.",
  interestedIn: "Choisissez au moins une option.",
  ageRange: "La tranche d'âge doit être comprise entre 18 et 99 ans.",
  maxDistanceKm: "La distance doit être comprise entre 1 et 300 km.",
  location: "Position invalide."
};

function translateApiError(error: ApiError): string | undefined {
  if (error.code === "validation_failed" && error.field) return fieldTranslations[error.field] ?? error.message;
  return translations[error.code];
}
