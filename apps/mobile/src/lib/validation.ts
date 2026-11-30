// Client-side validation mirrors the server rules to give instant feedback.
// The server remains the source of truth and re-validates everything.

export const MIN_AGE = 18;
export const MAX_AGE = 99;
export const MAX_BIO = 500;
export const MAX_INTERESTS = 10;
export const MAX_PHOTOS = 6;

export function isValidEmail(email: string): boolean {
  const v = email.trim();
  return v.length >= 3 && v.length <= 254 && /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v);
}

/** Returns an error message, or null when the password is acceptable. */
export function passwordError(password: string): string | null {
  if (password.length < 8) return "8 caractères minimum.";
  if (password.length > 72) return "72 caractères maximum.";
  if (!/\p{L}/u.test(password) || !/\p{N}/u.test(password)) return "Utilisez au moins une lettre et un chiffre.";
  return null;
}

export function firstNameError(name: string): string | null {
  const v = name.trim();
  if (!v) return "Indiquez votre prénom.";
  if ([...v].length > 40) return "40 caractères maximum.";
  if (!/^[\p{L} '’.-]+$/u.test(v)) return "Uniquement des lettres, espaces, tirets ou apostrophes.";
  return null;
}

export function ageAt(birth: Date, now: Date): number {
  let age = now.getFullYear() - birth.getFullYear();
  const m = now.getMonth() - birth.getMonth();
  if (m < 0 || (m === 0 && now.getDate() < birth.getDate())) age--;
  return age;
}

/**
 * Builds an ISO date (YYYY-MM-DD) from day/month/year fields and validates
 * it. Returns either { value } or { error }.
 */
export function parseBirthdate(day: string, month: string, year: string, now = new Date()): { value?: string; error?: string } {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { error: "Date incomplète." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageAt(date, now);
  if (date > now || age < MIN_AGE) {
    return { error: "Vous devez avoir au moins 18 ans pour vous inscrire." };
  }
  if (age > MAX_AGE) {
    return { error: "Vérifiez l'année de naissance." };
  }
  const pad = (n: number) => String(n).padStart(2, "0");
  return { value: `${y}-${pad(m)}-${pad(d)}` };
}

/** Coordinates are rounded (~1 km) before leaving the device. */
export function roundCoordinate(v: number): number {
  return Math.round(v * 100) / 100;
}
