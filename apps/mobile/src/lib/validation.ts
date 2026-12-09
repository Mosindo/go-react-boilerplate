// Client-side validation mirrors the API rules to give instant feedback.
// The server remains the authority: it re-validates everything.

export const MIN_AGE = 18;
export const MAX_AGE = 99;
export const MAX_INTERESTS = 10;
export const MAX_BIO = 500;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function validateEmail(email: string): string | null {
  const value = normalizeEmail(email);
  if (!value) {
    return "Saisissez votre email.";
  }
  if (value.length > 254 || !/^[^\s@<>()]+@[^\s@<>()]+\.[^\s@<>()]+$/.test(value)) {
    return "Adresse email invalide.";
  }
  return null;
}

export function validatePassword(password: string): string | null {
  if (new TextEncoder().encode(password).length > 72) {
    return "Mot de passe trop long (72 octets maximum).";
  }
  if ([...password].length < 8 || !/\p{L}/u.test(password) || !/\p{N}/u.test(password)) {
    return "8 caractères minimum, dont une lettre et un chiffre.";
  }
  return null;
}

export function validateFirstName(name: string): string | null {
  const value = name.trim().replace(/\s+/g, " ");
  if (!value) {
    return "Indiquez votre prénom.";
  }
  if ([...value].length > 40 || !/^\p{L}[\p{L}\p{M} '’-]*$/u.test(value)) {
    return "Lettres, espaces, tirets et apostrophes uniquement (40 max).";
  }
  return null;
}

/** Parses day/month/year inputs into an ISO date (YYYY-MM-DD) or null. */
export function toIsoDate(day: string, month: string, year: string): string | null {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.trim().length !== 4) {
    return null;
  }
  const date = new Date(Date.UTC(y, m - 1, d));
  if (date.getUTCFullYear() !== y || date.getUTCMonth() !== m - 1 || date.getUTCDate() !== d) {
    return null;
  }
  return `${y.toString().padStart(4, "0")}-${m.toString().padStart(2, "0")}-${d.toString().padStart(2, "0")}`;
}

export function ageOn(isoBirthdate: string, now: Date = new Date()): number {
  const [y, m, d] = isoBirthdate.split("-").map(Number);
  let age = now.getUTCFullYear() - y;
  const month = now.getUTCMonth() + 1;
  if (month < m || (month === m && now.getUTCDate() < d)) {
    age -= 1;
  }
  return age;
}

export function validateBirthdate(isoDate: string | null, now: Date = new Date()): string | null {
  if (!isoDate) {
    return "Date de naissance invalide.";
  }
  const age = ageOn(isoDate, now);
  if (age < MIN_AGE) {
    return "Lueur est réservée aux personnes majeures.";
  }
  if (age > 120) {
    return "Date de naissance invalide.";
  }
  return null;
}

/** Normalises a password-reset code to the API's alphabet (XXXXX-XXXXX). */
export function normalizeResetCode(code: string): string {
  return code.toUpperCase().replace(/[^ABCDEFGHJKLMNPQRSTUVWXYZ23456789]/g, "");
}
