export const MIN_AGE = 18;

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim());
}

/** Mirrors the server password policy for instant feedback. */
export function passwordProblem(password: string): string | null {
  if (password.length < 8) {
    return "Au moins 8 caractères.";
  }
  if (new TextEncoder().encode(password).length > 72) {
    return "72 caractères maximum.";
  }
  if (!/[0-9]/.test(password) || !/[^0-9\s]/.test(password)) {
    return "Au moins une lettre et un chiffre.";
  }
  return null;
}

export function ageFromBirthdate(birthdate: Date, now = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const m = now.getMonth() - birthdate.getMonth();
  if (m < 0 || (m === 0 && now.getDate() < birthdate.getDate())) {
    age -= 1;
  }
  return age;
}

export type BirthdateResult = { ok: true; iso: string; age: number } | { ok: false; error: string };

/** Parses day/month/year inputs into an ISO date and checks the age rule. */
export function parseBirthdate(day: string, month: string, year: string, now = new Date()): BirthdateResult {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { ok: false, error: "Entrez une date complète (JJ/MM/AAAA)." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d || y < 1900) {
    return { ok: false, error: "Cette date n'existe pas." };
  }
  const age = ageFromBirthdate(date, now);
  if (age < MIN_AGE) {
    return { ok: false, error: "Meetsme est réservé aux personnes de 18 ans et plus." };
  }
  if (age > 100) {
    return { ok: false, error: "Vérifiez l'année de naissance." };
  }
  const iso = `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
  return { ok: true, iso, age };
}

export function splitIsoDate(iso: string): { day: string; month: string; year: string } {
  const [year = "", month = "", day = ""] = iso.split("-");
  return { day, month, year };
}

const NAME_PATTERN = /^[\p{L}\p{M}' ’.-]{1,40}$/u;

export function firstNameProblem(name: string): string | null {
  const trimmed = name.trim();
  if (!trimmed) {
    return "Indiquez votre prénom.";
  }
  if (!NAME_PATTERN.test(trimmed)) {
    return "Lettres, espaces, tirets et apostrophes uniquement (40 max).";
  }
  return null;
}
