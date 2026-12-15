// Pure, dependency-free validation helpers shared by forms. The server is the
// source of truth; these only give fast feedback.

export const MIN_AGE = 18;
export const MAX_AGE = 99;
export const MAX_BIO = 500;
export const MAX_INTERESTS = 10;
export const MAX_PHOTOS = 6;

export function normalizeEmail(value: string): string {
  return value.trim().toLowerCase();
}

export function isValidEmail(value: string): boolean {
  return /^[^\s@<>()]+@[^\s@<>()]+\.[^\s@<>()]{2,}$/.test(normalizeEmail(value));
}

export function passwordProblem(value: string): string | null {
  if (value.length < 8) {
    return "8 caractères minimum.";
  }
  if (!/\p{L}/u.test(value) || !/\p{N}/u.test(value)) {
    return "Au moins une lettre et un chiffre.";
  }
  return null;
}

export function ageOn(birthdate: Date, now: Date): number {
  let age = now.getUTCFullYear() - birthdate.getUTCFullYear();
  const m = now.getUTCMonth() - birthdate.getUTCMonth();
  if (m < 0 || (m === 0 && now.getUTCDate() < birthdate.getUTCDate())) {
    age -= 1;
  }
  return age;
}

export type BirthdateResult = { ok: true; iso: string; age: number } | { ok: false; error: string };

/** Validates day/month/year inputs and returns an ISO date (YYYY-MM-DD). */
export function parseBirthdate(day: string, month: string, year: string, now: Date = new Date()): BirthdateResult {
  const d = Number.parseInt(day, 10);
  const m = Number.parseInt(month, 10);
  const y = Number.parseInt(year, 10);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.trim().length !== 4) {
    return { ok: false, error: "Date de naissance incomplète." };
  }
  const date = new Date(Date.UTC(y, m - 1, d));
  if (date.getUTCFullYear() !== y || date.getUTCMonth() !== m - 1 || date.getUTCDate() !== d) {
    return { ok: false, error: "Cette date n'existe pas." };
  }
  if (date.getTime() > now.getTime()) {
    return { ok: false, error: "Cette date est dans le futur." };
  }
  const age = ageOn(date, now);
  if (age < MIN_AGE) {
    return { ok: false, error: "Meetsme est réservé aux personnes majeures (18 ans et plus)." };
  }
  if (age > MAX_AGE + 20) {
    return { ok: false, error: "Vérifiez l'année de naissance." };
  }
  const iso = `${String(y).padStart(4, "0")}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
  return { ok: true, iso, age };
}

export function firstNameProblem(value: string): string | null {
  const trimmed = value.trim();
  if (!trimmed) {
    return "Indiquez votre prénom.";
  }
  if ([...trimmed].length > 40) {
    return "40 caractères maximum.";
  }
  if (!/^[\p{L}\p{M}' ’-]+$/u.test(trimmed)) {
    return "Lettres, espaces, tirets et apostrophes uniquement.";
  }
  return null;
}

export function clampAgeRange(min: number, max: number): [number, number] {
  const lo = Math.max(MIN_AGE, Math.min(min, MAX_AGE));
  const hi = Math.max(lo, Math.min(max, MAX_AGE));
  return [lo, hi];
}
