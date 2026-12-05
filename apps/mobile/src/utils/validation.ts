export const MIN_AGE = 18;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalizeEmail(email));
}

/** Mirrors the API policy: 8-72 chars with at least one letter and one digit. */
export function passwordProblem(password: string): string | null {
  if (password.length < 8) {
    return "8 caractères minimum.";
  }
  if (password.length > 72) {
    return "72 caractères maximum.";
  }
  if (!/\p{L}/u.test(password) || !/\d/.test(password)) {
    return "Ajoutez au moins une lettre et un chiffre.";
  }
  return null;
}

export type BirthdateParts = { day: string; month: string; year: string };

export function ageFrom(birthdate: Date, now: Date = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const beforeBirthday =
    now.getMonth() < birthdate.getMonth() ||
    (now.getMonth() === birthdate.getMonth() && now.getDate() < birthdate.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

/**
 * Validates day/month/year inputs and returns an ISO date (YYYY-MM-DD).
 * The server re-validates; this only gives immediate feedback.
 */
export function parseBirthdate(parts: BirthdateParts, now: Date = new Date()): { iso: string } | { error: string } {
  const day = Number(parts.day);
  const month = Number(parts.month);
  const year = Number(parts.year);
  if (!Number.isInteger(day) || !Number.isInteger(month) || !Number.isInteger(year) || parts.year.length !== 4) {
    return { error: "Date incomplète." };
  }
  const date = new Date(year, month - 1, day);
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageFrom(date, now);
  if (age < MIN_AGE) {
    return { error: "Braise est réservé aux personnes majeures (18 ans et plus)." };
  }
  if (age > 110) {
    return { error: "Vérifiez l'année de naissance." };
  }
  const iso = `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
  return { iso };
}

export function splitIsoDate(iso: string): BirthdateParts {
  const [year = "", month = "", day = ""] = iso.split("-");
  return { day, month, year };
}
