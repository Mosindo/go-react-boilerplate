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

const messages: Record<string, string> = {
  network_error: "Connexion impossible. Vérifiez votre réseau et réessayez.",
  timeout: "Le serveur met trop de temps à répondre. Réessayez.",
  not_configured: "L'adresse du serveur n'est pas configurée (EXPO_PUBLIC_API_URL).",
  internal_error: "Une erreur est survenue. Réessayez dans un instant.",
  unavailable: "Service momentanément indisponible.",
  rate_limited: "Doucement ! Trop de tentatives, réessayez dans un instant.",
  unauthorized: "Votre session a expiré. Reconnectez-vous.",
  invalid_request: "Requête invalide.",
  invalid_email: "Adresse e-mail invalide.",
  weak_password: "Le mot de passe doit contenir 8 à 72 caractères, dont au moins une lettre et un chiffre.",
  email_exists: "Un compte existe déjà avec cette adresse e-mail.",
  invalid_credentials: "E-mail ou mot de passe incorrect.",
  invalid_reset_code: "Code invalide ou expiré.",
  invalid_first_name: "Le prénom doit contenir uniquement des lettres (40 max).",
  invalid_birthdate: "Date de naissance invalide.",
  underage: "Lueur est réservée aux personnes majeures (18 ans et plus).",
  invalid_gender: "Genre invalide.",
  text_too_long: "Texte trop long.",
  too_many_interests: "10 centres d'intérêt maximum.",
  unknown_interest: "Centre d'intérêt inconnu.",
  invalid_location: "Position invalide.",
  invalid_preferences: "Préférences invalides.",
  profile_not_found: "Ce profil n'est plus disponible.",
  profile_incomplete: "Complétez votre profil pour découvrir d'autres personnes.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  photo_not_found: "Photo introuvable.",
  too_many_photos: "6 photos maximum.",
  last_photo: "Votre profil doit garder au moins une photo. Remplacez-la plutôt.",
  unsupported_image: "Format non pris en charge (JPEG, PNG ou WebP).",
  image_too_large: "Image trop lourde (10 Mo maximum).",
  image_too_small: "Image trop petite (200 × 200 pixels minimum).",
  image_corrupt: "Cette image est illisible.",
  match_not_found: "Cette conversation n'est plus disponible.",
  empty_message: "Le message est vide.",
  message_too_long: "Message trop long (2000 caractères maximum).",
  invalid_reason: "Motif de signalement invalide.",
  user_not_found: "Utilisateur introuvable."
};

/** Turns any thrown value into a user-facing French message. */
export function errorMessage(error: unknown, fallback = messages.internal_error): string {
  if (error instanceof ApiError) {
    return messages[error.code] ?? fallback;
  }
  return fallback;
}

export function isApiError(error: unknown, code: string): boolean {
  return error instanceof ApiError && error.code === code;
}
