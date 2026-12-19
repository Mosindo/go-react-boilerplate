export const MIN_AGE = 18;
export const MAX_INTERESTS = 10;
export const MAX_PHOTOS = 6;
export const BIO_MAX = 500;

const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function isValidEmail(email: string): boolean {
  const normalized = normalizeEmail(email);
  return normalized.length <= 254 && emailPattern.test(normalized);
}

/** Mirrors the server rule: 8-72 characters, at least one letter and one digit. */
export function passwordProblem(password: string): string | null {
  if (password.length < 8) {
    return "8 caractères minimum.";
  }
  if (new TextEncoder().encode(password).length > 72) {
    return "72 caractères maximum.";
  }
  if (!/\p{L}/u.test(password) || !/\p{N}/u.test(password)) {
    return "Au moins une lettre et un chiffre.";
  }
  return null;
}

export function firstNameProblem(name: string): string | null {
  const trimmed = name.trim().replace(/\s+/g, " ");
  if (!trimmed) {
    return "Indiquez votre prénom.";
  }
  if (trimmed.length > 40) {
    return "40 caractères maximum.";
  }
  if (!/^[\p{L}\p{M}' ’-]+$/u.test(trimmed)) {
    return "Uniquement des lettres, espaces, tirets ou apostrophes.";
  }
  return null;
}

export function ageOn(birth: Date, now: Date): number {
  let age = now.getFullYear() - birth.getFullYear();
  const beforeBirthday =
    now.getMonth() < birth.getMonth() || (now.getMonth() === birth.getMonth() && now.getDate() < birth.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export type BirthdateResult = { ok: true; iso: string; age: number } | { ok: false; error: string };

/** Validates a day/month/year triple typed by the user. */
export function parseBirthdate(day: string, month: string, year: string, now: Date = new Date()): BirthdateResult {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { ok: false, error: "Date incomplète (JJ / MM / AAAA)." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { ok: false, error: "Cette date n'existe pas." };
  }
  const age = ageOn(date, now);
  if (date > now || age > 100) {
    return { ok: false, error: "Date de naissance invalide." };
  }
  if (age < MIN_AGE) {
    return { ok: false, error: "Lueur est réservée aux personnes majeures." };
  }
  const iso = `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
  return { ok: true, iso, age };
}
