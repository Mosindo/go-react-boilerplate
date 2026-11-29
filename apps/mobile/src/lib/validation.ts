const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function normalizeEmail(value: string): string {
  return value.trim().toLowerCase();
}

export function validateEmail(value: string): string | null {
  const email = normalizeEmail(value);
  if (!email) return "Saisissez votre email.";
  if (email.length > 254 || !EMAIL_PATTERN.test(email)) return "Cet email ne semble pas valide.";
  return null;
}

/** Mirrors the API rule: 8-72 characters with at least one letter and one digit. */
export function validatePassword(value: string): string | null {
  if (value.length < 8) return "Au moins 8 caractères.";
  if (new TextEncoder().encode(value).length > 72) return "72 caractères maximum.";
  if (!/[0-9]/.test(value) || !/[A-Za-zÀ-ÿ]/.test(value)) return "Ajoutez au moins une lettre et un chiffre.";
  return null;
}

export function validateFirstName(value: string): string | null {
  const name = value.trim();
  if (!name) return "Saisissez votre prénom.";
  if (name.length > 40) return "40 caractères maximum.";
  if (!/^[\p{L}\p{M}' .’-]+$/u.test(name)) return "Uniquement des lettres, espaces, tirets ou apostrophes.";
  return null;
}

export type BirthdateParts = { day: string; month: string; year: string };

export function ageOn(birthdate: Date, now = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const m = now.getMonth() - birthdate.getMonth();
  if (m < 0 || (m === 0 && now.getDate() < birthdate.getDate())) age -= 1;
  return age;
}

/**
 * Parses DD/MM/YYYY parts. Returns the ISO date (YYYY-MM-DD) and age, or an
 * error message. Adults only (18+), like the server.
 */
export function parseBirthdate(
  parts: BirthdateParts,
  now = new Date()
): { iso: string; age: number } | { error: string } {
  const day = Number(parts.day);
  const month = Number(parts.month);
  const year = Number(parts.year);
  if (!Number.isInteger(day) || !Number.isInteger(month) || !Number.isInteger(year) || parts.year.length !== 4) {
    return { error: "Saisissez une date complète (JJ/MM/AAAA)." };
  }
  const date = new Date(year, month - 1, day);
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageOn(date, now);
  if (age < 18) return { error: "Hearth est réservé aux personnes majeures (18 ans et plus)." };
  if (age > 99) return { error: "Vérifiez l'année de naissance." };
  const iso = `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
  return { iso, age };
}

export function splitIsoDate(iso: string): BirthdateParts {
  const [year = "", month = "", day = ""] = iso.split("-");
  return { day, month, year };
}
