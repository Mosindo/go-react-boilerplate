import { ApiError } from "../api/client";

const messages: Record<string, string> = {
  network: "Connexion impossible. Vérifiez votre réseau.",
  timeout: "Le serveur met trop de temps à répondre.",
  rate_limited: "Doucement ! Réessayez dans quelques instants.",
  session_expired: "Votre session a expiré. Reconnectez-vous.",
  invalid_credentials: "E-mail ou mot de passe incorrect.",
  email_exists: "Un compte existe déjà avec cet e-mail.",
  invalid_email: "Adresse e-mail invalide.",
  weak_password: "Le mot de passe doit contenir 8 caractères minimum, dont une lettre et un chiffre.",
  invalid_reset_code: "Code invalide ou expiré.",
  wrong_password: "Mot de passe incorrect.",
  invalid_first_name: "Prénom invalide (lettres uniquement, 40 caractères max).",
  invalid_birthdate: "Date de naissance invalide.",
  too_young: "Lueur est réservée aux personnes majeures (18 ans et plus).",
  invalid_gender: "Choisissez votre genre.",
  field_too_long: "Un des champs est trop long.",
  too_many_interests: "10 centres d'intérêt maximum.",
  invalid_preferences: "Préférences invalides.",
  invalid_location: "Position invalide.",
  profile_incomplete: "Ajoutez au moins une photo pour découvrir des profils.",
  profile_required: "Créez d'abord votre profil.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  profile_not_found: "Ce profil n'est plus disponible.",
  too_many_photos: "6 photos maximum.",
  unsupported_type: "Format non pris en charge (JPEG, PNG ou WebP).",
  file_too_large: "Photo trop lourde (10 Mo maximum).",
  invalid_image: "Cette image n'est pas valide ou est trop petite.",
  conversation_not_found: "Cette conversation n'est plus disponible.",
  empty_message: "Le message est vide.",
  message_too_long: "Message trop long (2000 caractères maximum).",
  invalid_reason: "Choisissez un motif.",
  not_configured: "L'application n'est pas configurée (EXPO_PUBLIC_API_URL)."
};

/** Human friendly (French) message for any thrown value. */
export function errorMessage(error: unknown, fallback = "Une erreur est survenue. Réessayez."): string {
  if (error instanceof ApiError) {
    return messages[error.code] ?? (error.status >= 500 ? fallback : error.message || fallback);
  }
  return fallback;
}

export function errorCode(error: unknown): string | null {
  return error instanceof ApiError ? error.code : null;
}
