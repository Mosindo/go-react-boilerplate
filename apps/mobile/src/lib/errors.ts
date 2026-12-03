// Maps stable API error codes to user-facing French messages.
const MESSAGES: Record<string, string> = {
  email_taken: "Un compte existe déjà avec cet e-mail.",
  invalid_email: "Adresse e-mail invalide.",
  invalid_credentials: "E-mail ou mot de passe incorrect.",
  wrong_password: "Mot de passe incorrect.",
  weak_password: "Le mot de passe doit contenir 8 caractères, des lettres et des chiffres.",
  invalid_reset_code: "Code invalide ou expiré.",
  invalid_refresh_token: "Votre session a expiré. Reconnectez-vous.",
  invalid_token: "Votre session a expiré. Reconnectez-vous.",
  missing_token: "Votre session a expiré. Reconnectez-vous.",
  rate_limited: "Trop de tentatives. Patientez un peu avant de réessayer.",
  invalid_first_name: "Prénom invalide.",
  invalid_birthdate: "Date de naissance invalide.",
  too_young: "Lueur est réservée aux personnes majeures.",
  birthdate_locked: "La date de naissance ne peut plus être modifiée.",
  invalid_gender: "Genre invalide.",
  bio_too_long: "Bio trop longue (500 caractères maximum).",
  too_many_interests: "8 centres d'intérêt maximum.",
  unknown_interest: "Centre d'intérêt inconnu.",
  invalid_preferences: "Préférences invalides.",
  invalid_location: "Localisation invalide.",
  profile_required: "Créez d'abord votre profil.",
  profile_incomplete: "Complétez votre profil (infos, préférences et une photo) pour découvrir des profils.",
  photo_required: "Choisissez une photo.",
  photo_too_large: "Photo trop lourde (10 Mo maximum).",
  unsupported_photo_type: "Format non pris en charge (JPEG ou PNG).",
  invalid_photo: "Ce fichier n'est pas une image valide.",
  photo_dimensions_too_large: "Image trop grande.",
  too_many_photos: "6 photos maximum.",
  last_photo: "Votre profil doit garder au moins une photo. Remplacez-la plutôt.",
  already_swiped: "Vous avez déjà répondu à ce profil.",
  not_found: "Ce contenu n'est plus disponible.",
  empty_message: "Votre message est vide.",
  message_too_long: "Message trop long (2000 caractères maximum).",
  details_too_long: "Détails trop longs.",
  invalid_target: "Action impossible.",
  network: "Connexion impossible. Vérifiez votre réseau et réessayez.",
  timeout: "Le serveur met trop de temps à répondre. Réessayez.",
  config: "L'adresse de l'API n'est pas configurée (EXPO_PUBLIC_API_URL)."
};

export function messageForCode(code: string | undefined, fallback = "Une erreur est survenue. Réessayez."): string {
  if (code && MESSAGES[code]) {
    return MESSAGES[code];
  }
  return fallback;
}
