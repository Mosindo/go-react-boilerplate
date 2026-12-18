import { Platform } from "react-native";
import { showGlobalError } from "../shared/feedback/store";
import { clearTokens, getTokensSnapshot, saveTokens } from "../store/tokenStore";

const REQUEST_TIMEOUT_MS = 15_000;

function resolveApiBaseUrl(): string {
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

export const API_BASE_URL = resolveApiBaseUrl();

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

/** Turns a relative API path (e.g. a signed photo URL) into an absolute URL. */
export function mediaUrl(path: string): string {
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
let sessionExpiredHandler: (() => void) | null = null;

export function onSessionExpired(handler: () => void): void {
  sessionExpiredHandler = handler;
}

// Single-flight refresh: concurrent 401s share one refresh request.
async function refreshTokens(): Promise<boolean> {
  const tokens = getTokensSnapshot();
  if (!tokens?.refreshToken) {
    return false;
  }
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      try {
        const res = await rawFetch("/auth/refresh", { method: "POST", body: { refreshToken: tokens.refreshToken } }, null);
        if (!res.ok) {
          return false;
        }
        const payload = (await res.json()) as { accessToken: string; refreshToken: string };
        await saveTokens({ accessToken: payload.accessToken, refreshToken: payload.refreshToken });
        return true;
      } catch {
        return false;
      } finally {
        setTimeout(() => {
          refreshInFlight = null;
        }, 0);
      }
    })();
  }
  return refreshInFlight;
}

async function rawFetch(path: string, options: RequestOptions, accessToken: string | null): Promise<Response> {
  if (!API_BASE_URL) {
    throw new ApiError(0, "L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL).");
  }
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  options.signal?.addEventListener("abort", () => controller.abort(), { once: true });

  const headers: Record<string, string> = { Accept: "application/json" };
  let body: BodyInit | undefined;
  if (options.form) {
    body = options.form;
  } else if (options.body !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(options.body);
  }
  if (accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }
  try {
    return await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? "GET",
      headers,
      body,
      signal: controller.signal
    });
  } finally {
    clearTimeout(timeout);
  }
}

async function readError(res: Response): Promise<string> {
  try {
    const payload = (await res.json()) as { error?: string };
    if (payload.error) {
      return translateError(payload.error);
    }
  } catch {
    // Non-JSON body.
  }
  return `Erreur ${res.status}`;
}

const errorTranslations: Record<string, string> = {
  "invalid credentials": "E-mail ou mot de passe incorrect.",
  "email already exists": "Un compte existe déjà avec cet e-mail.",
  "invalid email address": "Adresse e-mail invalide.",
  "password must be 8 to 128 characters and contain at least one letter and one digit":
    "Le mot de passe doit contenir 8 caractères minimum, dont une lettre et un chiffre.",
  "invalid or expired reset code": "Code invalide ou expiré.",
  "incorrect password": "Mot de passe incorrect.",
  "too many requests, please slow down": "Trop de tentatives. Patientez un instant puis réessayez.",
  "you must be at least 18 years old": "Vous devez avoir au moins 18 ans.",
  "first name must contain 1 to 40 letters": "Le prénom doit contenir entre 1 et 40 lettres.",
  "birthdate must use the YYYY-MM-DD format": "Date de naissance invalide.",
  "birthdate is not plausible": "Date de naissance invalide.",
  "a profile can hold up to 6 photos": "Vous pouvez ajouter 6 photos maximum.",
  "only JPEG, PNG and WebP images are accepted": "Formats acceptés : JPEG, PNG ou WebP.",
  "image must be at least 200x200 pixels": "La photo doit mesurer au moins 200 × 200 pixels.",
  "photo must be 10 MB or smaller": "La photo ne doit pas dépasser 10 Mo.",
  "conversation not available": "Cette conversation n'est plus disponible.",
  "this profile is not available": "Ce profil n'est plus disponible.",
  "you already answered this profile": "Vous avez déjà répondu à ce profil.",
  "complete your profile (with at least one photo) to discover members":
    "Complétez votre profil (avec au moins une photo) pour découvrir des membres."
};

function translateError(message: string): string {
  return errorTranslations[message] ?? message;
}

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const useAuth = options.auth !== false;
  let res: Response;
  try {
    res = await rawFetch(path, options, useAuth ? (getTokensSnapshot()?.accessToken ?? null) : null);
    if (res.status === 401 && useAuth && (await refreshTokens())) {
      res = await rawFetch(path, options, getTokensSnapshot()?.accessToken ?? null);
    }
  } catch (err) {
    if (err instanceof ApiError) {
      throw err;
    }
    const aborted = (err as { name?: string }).name === "AbortError";
    const message = aborted
      ? "La requête a pris trop de temps. Vérifiez votre connexion."
      : "Connexion impossible au serveur. Vérifiez votre réseau.";
    if (!options.signal?.aborted) {
      showGlobalError(message);
    }
    throw new ApiError(0, message);
  }

  if (!res.ok) {
    const message = await readError(res);
    if (res.status === 401 && useAuth) {
      await clearTokens();
      sessionExpiredHandler?.();
      throw new ApiError(401, "Votre session a expiré. Reconnectez-vous.");
    }
    if (res.status >= 500) {
      showGlobalError("Le serveur rencontre un problème. Réessayez dans un instant.");
    }
    throw new ApiError(res.status, message);
  }

  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

/** Builds a multipart body for a local image (native file URI or web blob URI). */
export async function imageFormData(uri: string): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts { uri, name, type } descriptors.
    form.append("photo", { uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return form;
}
