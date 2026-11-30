// Maps API error codes to user-facing French messages. Kept free of React
// Native imports so it can be unit tested in Node.

const messages: Record<string, string> = {
  invalid_credentials: "E-mail ou mot de passe incorrect.",
  email_taken: "Un compte existe déjà avec cet e-mail.",
  invalid_email: "Adresse e-mail invalide.",
  weak_password: "Mot de passe trop faible : 8 caractères avec au moins une lettre et un chiffre.",
  invalid_reset_code: "Code invalide ou expiré.",
  invalid_refresh_token: "Votre session a expiré. Reconnectez-vous.",
  unauthorized: "Votre session a expiré. Reconnectez-vous.",
  underage: "Vous devez avoir au moins 18 ans.",
  invalid_first_name: "Prénom invalide.",
  invalid_birthdate: "Date de naissance invalide.",
  invalid_preferences: "Préférences invalides.",
  too_many_interests: "10 centres d'intérêt maximum.",
  invalid_location: "Position invalide.",
  profile_required: "Complétez d'abord votre profil.",
  profile_not_found: "Ce profil n'est plus disponible.",
  photo_limit: "Vous avez déjà 6 photos. Supprimez-en une pour en ajouter.",
  unsupported_image: "Format non pris en charge (JPEG, PNG ou WebP).",
  image_too_small: "Image trop petite (200 × 200 px minimum).",
  image_too_large: "Image trop lourde (10 Mo maximum).",
  image_corrupt: "Impossible de lire cette image.",
  conversation_not_found: "Cette conversation n'existe plus.",
  invalid_message: "Message vide ou trop long (2000 caractères max).",
  rate_limited: "Doucement ! Réessayez dans un instant.",
  network: "Connexion impossible. Vérifiez votre réseau.",
  timeout: "Le serveur met trop de temps à répondre.",
  not_configured: "Adresse du serveur non configurée (EXPO_PUBLIC_API_URL).",
  user_not_found: "Ce membre n'existe plus."
};

export function errorMessage(err: unknown, fallback = "Une erreur est survenue. Réessayez."): string {
  if (err && typeof err === "object" && "code" in err) {
    const code = String((err as { code: unknown }).code);
    if (messages[code]) return messages[code];
  }
  return fallback;
}

export function errorCode(err: unknown): string | null {
  return err && typeof err === "object" && "code" in err ? String((err as { code: unknown }).code) : null;
}
