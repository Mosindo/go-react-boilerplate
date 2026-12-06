export const MIN_AGE = 18;
export const MAX_AGE = 99;

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim());
}

/** Mirrors the server policy: 8-72 characters with at least a letter and a digit. */
export function passwordError(password: string): string | null {
  if (password.length < 8) {
    return "8 caractères minimum.";
  }
  if (password.length > 72) {
    return "72 caractères maximum.";
  }
  if (!/[0-9]/.test(password) || !/[^0-9\s]/.test(password)) {
    return "Au moins une lettre et un chiffre.";
  }
  return null;
}

export function ageFrom(birthDate: Date, now: Date = new Date()): number {
  let age = now.getFullYear() - birthDate.getFullYear();
  const beforeBirthday =
    now.getMonth() < birthDate.getMonth() || (now.getMonth() === birthDate.getMonth() && now.getDate() < birthDate.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export type BirthDateParts = { day: string; month: string; year: string };

/** Validates DD/MM/YYYY parts and returns an ISO date (YYYY-MM-DD) or an error. */
export function parseBirthDate(parts: BirthDateParts, now: Date = new Date()): { iso?: string; error?: string } {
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
  if (date.getTime() > now.getTime() || age > 119) {
    return { error: "Date de naissance invalide." };
  }
  if (age < MIN_AGE) {
    return { error: "Lueur est réservé aux personnes majeures (18 ans et plus)." };
  }
  const iso = `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
  return { iso };
}

export function splitIsoDate(iso: string): BirthDateParts {
  const [year = "", month = "", day = ""] = iso.split("-");
  return { day, month, year };
}

const NAME_PATTERN = /^[\p{L}][\p{L} .'’-]{0,39}$/u;

export function firstNameError(name: string): string | null {
  const trimmed = name.trim().replace(/\s+/g, " ");
  if (!trimmed) {
    return "Indiquez votre prénom.";
  }
  if (!NAME_PATTERN.test(trimmed)) {
    return "Lettres uniquement, 40 caractères maximum.";
  }
  return null;
}
