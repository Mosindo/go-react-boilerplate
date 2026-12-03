// Client-side validation mirrors the API rules for instant feedback. The API
// remains the source of truth and re-validates everything.

export const MIN_AGE = 18;
export const MAX_BIO = 500;
export const MAX_INTERESTS = 8;
export const MAX_PHOTOS = 6;

export function isValidEmail(email: string): boolean {
  return /^[^\s@<>"]+@[^\s@<>"]+\.[^\s@<>"]+$/.test(email.trim());
}

export function passwordProblem(password: string): string | null {
  if (password.length < 8) {
    return "8 caractères minimum.";
  }
  if (new TextEncoder().encode(password).length > 72) {
    return "72 caractères maximum.";
  }
  if (!/\p{L}/u.test(password) || !/\d/.test(password)) {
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
  if (!/^[\p{L}\p{M}][\p{L}\p{M} '’.-]*$/u.test(trimmed)) {
    return "Lettres, espaces, tirets et apostrophes uniquement.";
  }
  return null;
}

export function ageOn(birth: Date, today: Date): number {
  let age = today.getFullYear() - birth.getFullYear();
  const beforeBirthday =
    today.getMonth() < birth.getMonth() || (today.getMonth() === birth.getMonth() && today.getDate() < birth.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export type BirthdateResult = { ok: true; iso: string; age: number } | { ok: false; error: string };

/** Parses "JJ/MM/AAAA" into an ISO date and enforces the 18+ rule. */
export function parseBirthdate(day: string, month: string, year: string, today: Date = new Date()): BirthdateResult {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { ok: false, error: "Date invalide." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { ok: false, error: "Date invalide." };
  }
  if (date > today) {
    return { ok: false, error: "Date invalide." };
  }
  const age = ageOn(date, today);
  if (age < MIN_AGE) {
    return { ok: false, error: "Lueur est réservée aux personnes majeures (18 ans et plus)." };
  }
  if (age > 120) {
    return { ok: false, error: "Date invalide." };
  }
  const iso = `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
  return { ok: true, iso, age };
}

export function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}
