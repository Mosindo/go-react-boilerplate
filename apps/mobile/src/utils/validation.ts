export const MIN_AGE = 18;
export const MAX_AGE = 99;
export const MAX_PHOTOS = 6;
export const MAX_INTERESTS = 10;
export const MAX_BIO = 500;
export const MAX_MESSAGE = 2000;

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const NAME_PATTERN = /^[\p{L}][\p{L} '\-]*$/u;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function validateEmail(email: string): string | null {
  const value = normalizeEmail(email);
  if (!value) return "Indiquez votre adresse e-mail.";
  if (value.length > 254 || !EMAIL_PATTERN.test(value)) return "Adresse e-mail invalide.";
  return null;
}

export function validatePassword(password: string): string | null {
  if (password.length < 8) return "8 caractères minimum.";
  if (password.length > 128) return "128 caractères maximum.";
  if (!/\p{L}/u.test(password) || !/\d/.test(password)) return "Au moins une lettre et un chiffre.";
  return null;
}

export function validateFirstName(name: string): string | null {
  const value = name.trim();
  if (!value) return "Indiquez votre prénom.";
  if (value.length > 40) return "40 caractères maximum.";
  if (!NAME_PATTERN.test(value)) return "Lettres, espaces, tirets et apostrophes uniquement.";
  return null;
}

export function ageFromBirthdate(birthdate: Date, today = new Date()): number {
  let age = today.getFullYear() - birthdate.getFullYear();
  const monthDelta = today.getMonth() - birthdate.getMonth();
  if (monthDelta < 0 || (monthDelta === 0 && today.getDate() < birthdate.getDate())) {
    age -= 1;
  }
  return age;
}

export type BirthdateParts = { day: string; month: string; year: string };

/** Returns an ISO date (YYYY-MM-DD) or an error message. */
export function parseBirthdate(parts: BirthdateParts): { iso: string } | { error: string } {
  const day = Number(parts.day);
  const month = Number(parts.month);
  const year = Number(parts.year);
  if (!Number.isInteger(day) || !Number.isInteger(month) || !Number.isInteger(year) || parts.year.length !== 4) {
    return { error: "Date de naissance incomplète (JJ/MM/AAAA)." };
  }
  const date = new Date(year, month - 1, day);
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageFromBirthdate(date);
  if (age < MIN_AGE) return { error: "Meetsme est réservé aux personnes majeures (18 ans et plus)." };
  if (age > MAX_AGE) return { error: "Vérifiez votre année de naissance." };
  const pad = (value: number) => String(value).padStart(2, "0");
  return { iso: `${year}-${pad(month)}-${pad(day)}` };
}

export function birthdatePartsFromIso(iso: string | undefined): BirthdateParts {
  if (!iso) return { day: "", month: "", year: "" };
  const [year = "", month = "", day = ""] = iso.split("-");
  return { day, month, year };
}

const SERVER_FIELD_MESSAGES: Record<string, string> = {
  required: "Ce champ est requis.",
  invalid: "Valeur invalide.",
  too_long: "Trop long.",
  too_short: "Trop court.",
  too_young: "Vous devez avoir au moins 18 ans.",
  out_of_range: "Valeur hors limites.",
  too_many: "Trop d'éléments sélectionnés.",
  unknown: "Valeur inconnue.",
  taken: "Déjà utilisé.",
  weak: "Mot de passe trop faible."
};

/** Maps server validation codes (`fields`) to readable French messages. */
export function translateFieldErrors(fields: Record<string, string>): Record<string, string> {
  const translated: Record<string, string> = {};
  for (const [field, code] of Object.entries(fields)) {
    translated[field] = SERVER_FIELD_MESSAGES[code] ?? code;
  }
  return translated;
}
