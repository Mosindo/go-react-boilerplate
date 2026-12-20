import { Platform } from "react-native";

function normalizeBaseUrl(value: string): string {
  return value.replace(/\/+$/, "");
}

function developmentFallbackBaseUrl(): string {
  return Platform.OS === "android" ? "http://10.0.2.2:18080" : "http://localhost:18080";
}

function resolveApiBaseUrl(): string {
  const explicitBaseUrl = process.env.EXPO_PUBLIC_API_URL?.trim();
  if (explicitBaseUrl) {
    return normalizeBaseUrl(explicitBaseUrl);
  }
  if (__DEV__) {
    return developmentFallbackBaseUrl();
  }
  return "";
}

export const API_BASE_URL = resolveApiBaseUrl();

export function websocketUrl(): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}/ws`;
}

export function networkHint(): string {
  if (process.env.EXPO_PUBLIC_API_URL) {
    return "Connexion impossible. Vérifiez votre réseau puis réessayez.";
  }
  if (!__DEV__) {
    return "L'adresse de l'API n'est pas configurée pour cette version (EXPO_PUBLIC_API_URL).";
  }
  if (Platform.OS === "android") {
    return "Connexion impossible. L'émulateur Android utilise 10.0.2.2 ; un téléphone a besoin de EXPO_PUBLIC_API_URL avec l'IP du réseau local.";
  }
  return "Connexion impossible. Sur un téléphone, définissez EXPO_PUBLIC_API_URL avec l'IP du réseau local.";
}
