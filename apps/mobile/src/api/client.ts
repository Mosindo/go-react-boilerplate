import { API_BASE_URL } from "./config";
import { clearSession, getSessionTokens, setSessionTokens } from "./session";
import type { AuthSession } from "./types";

const TIMEOUT_MS = 15_000;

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

/** User-facing message for any thrown error. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue. Réessayez."): string {
  if (error instanceof ApiError) {
    return FRIENDLY_MESSAGES[error.code] ?? (error.status >= 500 ? fallback : error.message);
  }
  if (error instanceof Error && error.message) {
    return error.message;
  }
  return fallback;
}

// The API answers in English with stable codes; the app speaks French.
const FRIENDLY_MESSAGES: Record<string, string> = {
  network_error: "Connexion impossible. Vérifiez votre réseau et réessayez.",
  timeout: "Le serveur met trop de temps à répondre. Réessayez.",
  rate_limited: "Doucement ! Trop d'actions d'un coup, réessayez dans un instant.",
  invalid_request: "Certains champs sont invalides.",
  email_exists: "Un compte existe déjà avec cet e-mail.",
  invalid_credentials: "E-mail ou mot de passe incorrect.",
  invalid_email: "Adresse e-mail invalide.",
  weak_password: "Le mot de passe doit faire 8 à 72 caractères avec au moins une lettre et un chiffre.",
  invalid_reset_code: "Code invalide ou expiré.",
  wrong_password: "Mot de passe incorrect.",
  invalid_first_name: "Le prénom doit contenir uniquement des lettres (40 max).",
  invalid_birthdate: "Date de naissance invalide.",
  underage: "Braise est réservé aux personnes majeures.",
  birthdate_locked: "La date de naissance ne peut pas être modifiée.",
  invalid_gender: "Genre invalide.",
  invalid_text: "Un texte est trop long ou contient des caractères invalides.",
  invalid_interests: "Choisissez jusqu'à 10 centres d'intérêt.",
  invalid_preferences: "Préférences invalides.",
  invalid_location: "Position invalide.",
  profile_required: "Créez d'abord votre profil.",
  profile_incomplete: "Terminez votre profil pour découvrir des personnes.",
  profile_unavailable: "Ce profil n'est plus disponible.",
  profile_not_found: "Ce profil n'est plus disponible.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  photo_limit: "6 photos maximum.",
  unsupported_image: "Formats acceptés : JPEG, PNG, WebP.",
  image_too_large: "Image trop lourde (10 Mo maximum).",
  image_too_small: "Image trop petite (200 × 200 px minimum).",
  image_corrupted: "Image illisible.",
  photo_not_found: "Photo introuvable.",
  invalid_message: "Le message doit contenir entre 1 et 2000 caractères.",
  conversation_not_found: "Cette conversation n'existe plus.",
  match_not_found: "Ce match n'existe plus.",
  invalid_reason: "Choisissez un motif.",
  self_action: "Action impossible sur votre propre compte."
};

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "DELETE";
  body?: unknown;
  formData?: FormData;
  auth?: boolean;
  signal?: AbortSignal;
};

let refreshing: Promise<boolean> | null = null;

/** Rotates the refresh token once, even if many requests hit a 401 together. */
async function refreshTokens(): Promise<boolean> {
  if (!refreshing) {
    refreshing = (async () => {
      const current = getSessionTokens();
      if (!current) {
        return false;
      }
      try {
        const session = await rawRequest<AuthSession>("/auth/refresh", {
          method: "POST",
          body: { refreshToken: current.refreshToken },
          auth: false
        });
        await setSessionTokens({ accessToken: session.accessToken, refreshToken: session.refreshToken });
        return true;
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          await clearSession();
        }
        return false;
      }
    })().finally(() => {
      refreshing = null;
    });
  }
  return refreshing;
}

async function rawRequest<T>(path: string, options: RequestOptions): Promise<T> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "network_error", "EXPO_PUBLIC_API_URL n'est pas configurée pour ce build.");
  }
  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.formData) {
    body = options.formData;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (options.auth !== false) {
    const tokens = getSessionTokens();
    if (tokens) {
      headers.Authorization = `Bearer ${tokens.accessToken}`;
    }
  }

  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.formData ? 60_000 : TIMEOUT_MS);
  options.signal?.addEventListener("abort", () => controller.abort(), { once: true });

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError") {
      throw new ApiError(0, options.signal?.aborted ? "aborted" : "timeout", "Délai dépassé.");
    }
    throw new ApiError(0, "network_error", "Connexion impossible.");
  } finally {
    clearTimeout(timeout);
  }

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
    throw new ApiError(
      response.status,
      data.code ?? `http_${response.status}`,
      data.error ?? `Erreur ${response.status}`
    );
  }
  return payload as T;
}

/**
 * Authenticated request. On an expired access token it refreshes the
 * session once and retries; if the refresh fails the user is signed out.
 */
export async function api<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  try {
    return await rawRequest<T>(path, options);
  } catch (error) {
    const retryable = error instanceof ApiError && error.status === 401 && options.auth !== false && getSessionTokens();
    if (!retryable) {
      throw error;
    }
    if (await refreshTokens()) {
      return rawRequest<T>(path, options);
    }
    throw error;
  }
}
