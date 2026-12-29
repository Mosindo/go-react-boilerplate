import { Platform } from "react-native";
import { API_BASE_URL } from "../config";
import { getTokens, getValidAccessToken, refreshTokens } from "./session";

export class ApiError extends Error {
  status: number;
  code: string;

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
  /** Multipart uploads pass FormData directly. */
  form?: FormData;
  query?: Record<string, string | number | undefined | null>;
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

const DEFAULT_TIMEOUT_MS = 15_000;

function buildUrl(path: string, query?: RequestOptions["query"]): string {
  const params = Object.entries(query ?? {})
    .filter(([, value]) => value !== undefined && value !== null && value !== "")
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`);
  return `${API_BASE_URL}${path}${params.length ? `?${params.join("&")}` : ""}`;
}

export function networkErrorMessage(): string {
  if (!API_BASE_URL) {
    return "L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).";
  }
  if (Platform.OS !== "web" && __DEV__ && !process.env.EXPO_PUBLIC_API_URL) {
    return "Impossible de joindre le serveur. Sur un téléphone, définissez EXPO_PUBLIC_API_URL avec l'IP locale de votre ordinateur.";
  }
  return "Impossible de joindre le serveur. Vérifiez votre connexion.";
}

async function send(path: string, options: RequestOptions, token: string | null): Promise<Response> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? DEFAULT_TIMEOUT_MS);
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
    return await fetch(buildUrl(path, options.query), {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      if (options.signal?.aborted) {
        throw error;
      }
      throw new ApiError(0, "timeout", "Le serveur met trop de temps à répondre. Réessayez.");
    }
    throw new ApiError(0, "network", networkErrorMessage());
  } finally {
    clearTimeout(timeout);
    options.signal?.removeEventListener("abort", onAbort);
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  let code = "http_error";
  let message = `Erreur ${response.status}`;
  try {
    const data = (await response.json()) as { error?: string; code?: string };
    code = data.code ?? code;
    message = data.error ?? message;
  } catch {
    // Non-JSON error body.
  }
  return new ApiError(response.status, code, message);
}

/**
 * Single entry point for every REST call. It attaches the access token,
 * refreshes it once on 401 and normalizes errors into ApiError.
 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const needsAuth = options.auth !== false;
  let token = needsAuth ? await getValidAccessToken() : null;
  let response = await send(path, options, token);

  if (response.status === 401 && needsAuth && token) {
    const refreshed = await refreshTokens();
    if (refreshed) {
      token = refreshed.accessToken;
      response = await send(path, options, token);
    } else if (getTokens()) {
      // The refresh failed without being rejected (offline, server restarting):
      // the session is still good, so this must not look like a sign-out.
      throw new ApiError(0, "network", networkErrorMessage());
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

/** Maps any thrown value to a user-facing French message. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue. Réessayez."): string {
  if (error instanceof ApiError) {
    return localizedMessages[error.code] ?? (error.status >= 500 ? fallback : error.message);
  }
  return fallback;
}

const localizedMessages: Record<string, string> = {
  network: networkErrorMessage(),
  body_too_large: "Contenu trop volumineux.",
  timeout: "Le serveur met trop de temps à répondre. Réessayez.",
  rate_limited: "Doucement ! Trop de requêtes, réessayez dans un instant.",
  invalid_credentials: "Email ou mot de passe incorrect.",
  email_taken: "Un compte existe déjà avec cet email.",
  email_banned: "Cette adresse email ne peut plus être utilisée sur Meetsme.",
  invalid_email: "Adresse email invalide.",
  weak_password: "Le mot de passe doit contenir 8 à 72 caractères, dont au moins une lettre et un chiffre.",
  invalid_reset_code: "Code invalide ou expiré.",
  wrong_password: "Mot de passe incorrect.",
  same_password: "Le nouveau mot de passe doit être différent de l'actuel.",
  underage: "Meetsme est réservé aux personnes majeures (18 ans et plus).",
  invalid_birthdate: "Date de naissance invalide.",
  invalid_first_name: "Prénom invalide (lettres, espaces, tirets et apostrophes uniquement).",
  bio_too_long: "La bio est limitée à 500 caractères.",
  too_many_interests: "Choisissez jusqu'à 10 centres d'intérêt.",
  unsupported_image_type: "Format non pris en charge. Utilisez une photo JPEG, PNG ou WebP.",
  image_too_large: "La photo dépasse 10 Mo.",
  invalid_image_dimensions: "La photo doit faire au moins 200 × 200 pixels.",
  invalid_image: "Ce fichier n'est pas une image valide.",
  photo_limit_reached: "Vous pouvez ajouter jusqu'à 6 photos.",
  profile_incomplete: "Complétez votre profil et ajoutez une photo pour découvrir des profils.",
  profile_unavailable: "Ce profil n'est plus disponible.",
  profile_paused: "Votre profil est en pause. Réactivez-le pour découvrir et liker des profils.",
  profile_under_review: "Votre profil est en cours de vérification : la découverte est suspendue pour le moment.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  swipe_not_undoable: "Trop tard : cette réponse ne peut plus être annulée.",
  already_matched: "C'est déjà un match avec cette personne.",
  conversation_not_found: "Cette conversation n'est plus disponible.",
  message_too_long: "Message limité à 2000 caractères.",
  empty_message: "Le message est vide.",
  invalid_location: "Position invalide."
};
