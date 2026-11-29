import { API_BASE_URL } from "./config";
import { sessionStore, type Session } from "../store/session";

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

type RequestOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  /** Attach the access token and transparently refresh it on 401. */
  auth?: boolean;
  signal?: AbortSignal;
  timeoutMs?: number;
};

type AuthPayload = {
  accessToken: string;
  refreshToken: string;
  user: Session["user"];
};

let refreshInFlight: Promise<boolean> | null = null;

/**
 * Rotates the refresh token once even if many requests hit 401 at the same
 * time. Returns false when the session is no longer valid (user signed out).
 */
export function refreshSession(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  const session = sessionStore.get();
  if (!session) return Promise.resolve(false);

  refreshInFlight = (async () => {
    try {
      const payload = await rawRequest<AuthPayload>("/auth/refresh", {
        method: "POST",
        body: { refreshToken: session.refreshToken },
        auth: false
      });
      await sessionStore.set({
        accessToken: payload.accessToken,
        refreshToken: payload.refreshToken,
        user: payload.user
      });
      return true;
    } catch (error) {
      if (error instanceof ApiError && (error.status === 401 || error.status === 400)) {
        await sessionStore.clear();
      }
      return false;
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}

// French copy for API error codes; unknown codes fall back to the server text.
const messagesByCode: Record<string, string> = {
  invalid_credentials: "Email ou mot de passe incorrect.",
  email_exists: "Un compte existe déjà avec cet email.",
  weak_password: "Le mot de passe doit contenir au moins 8 caractères, dont une lettre et un chiffre.",
  invalid_reset_code: "Code invalide ou expiré.",
  invalid_password: "Mot de passe incorrect.",
  invalid_refresh_token: "Votre session a expiré. Reconnectez-vous.",
  unauthorized: "Votre session a expiré. Reconnectez-vous.",
  rate_limited: "Trop de tentatives. Patientez un instant puis réessayez.",
  invalid_image: "Ce fichier n'est pas une photo valide (JPEG, PNG ou WebP, au moins 300×300 px).",
  file_too_large: "La photo doit faire moins de 10 Mo.",
  photo_limit: "Vous pouvez ajouter jusqu'à 6 photos.",
  last_photo: "Votre profil doit garder au moins une photo. Remplacez-la plutôt.",
  profile_required: "Complétez d'abord votre profil.",
  profile_incomplete: "Complétez votre profil (avec une photo) avant de liker.",
  profile_unavailable: "Ce profil n'est plus disponible.",
  invalid_message: "Le message est vide ou trop long (2000 caractères max).",
  invalid_firstName: "Le prénom doit contenir uniquement des lettres (40 max).",
  invalid_birthdate: "Vous devez avoir au moins 18 ans.",
  invalid_bio: "La bio est limitée à 500 caractères.",
  invalid_interestIds: "Choisissez jusqu'à 10 centres d'intérêt.",
  not_found: "Élément introuvable.",
  self_target: "Action impossible sur votre propre profil."
};

function friendlyMessage(status: number, code: string | undefined, serverMessage: string | undefined): string {
  if (code && messagesByCode[code]) return messagesByCode[code];
  if (status === 429) return messagesByCode.rate_limited;
  if (status >= 500) return "Le service est momentanément indisponible. Réessayez dans un instant.";
  return serverMessage ?? `Erreur inattendue (${status}).`;
}

async function rawRequest<T>(path: string, options: RequestOptions): Promise<T> {
  if (!API_BASE_URL) {
    throw new NetworkError("L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? 15_000);
  if (options.signal) {
    if (options.signal.aborted) controller.abort();
    else options.signal.addEventListener("abort", () => controller.abort(), { once: true });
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
    const token = sessionStore.get()?.accessToken;
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } catch (error) {
    if ((error as { name?: string }).name === "AbortError" && !options.signal?.aborted) {
      throw new NetworkError("La requête a expiré. Vérifiez votre connexion.");
    }
    if ((error as { name?: string }).name === "AbortError") throw error;
    throw new NetworkError("Connexion impossible. Vérifiez votre réseau et réessayez.");
  } finally {
    clearTimeout(timeout);
  }

  const text = await response.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = undefined;
    }
  }
  if (!response.ok) {
    const payload = (data ?? {}) as { error?: string; code?: string };
    throw new ApiError(response.status, payload.code ?? "http_error", friendlyMessage(response.status, payload.code, payload.error));
  }
  return data as T;
}

export async function api<T = void>(path: string, options: RequestOptions = {}): Promise<T> {
  try {
    return await rawRequest<T>(path, options);
  } catch (error) {
    const canRetry = options.auth !== false && error instanceof ApiError && error.status === 401 && sessionStore.get();
    if (!canRetry) throw error;
    const refreshed = await refreshSession();
    if (!refreshed) throw error;
    return rawRequest<T>(path, options);
  }
}

export function errorMessage(error: unknown, fallback = "Une erreur est survenue."): string {
  if (error instanceof ApiError || error instanceof NetworkError) return error.message;
  if (error instanceof Error && error.message) return error.message;
  return fallback;
}
