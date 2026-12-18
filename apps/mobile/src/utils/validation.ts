// Client-side validation mirrors the server rules for instant feedback. The
// server remains the source of truth and re-validates everything.

export const MIN_AGE = 18;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function validateEmail(email: string): string | null {
  const value = normalizeEmail(email);
  if (!value) {
    return "Saisissez votre adresse e-mail.";
  }
  if (!/^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/.test(value)) {
    return "Adresse e-mail invalide.";
  }
  return null;
}

export function validatePassword(password: string): string | null {
  if (password.length < 8 || password.length > 128) {
    return "8 caractères minimum.";
  }
  if (!/\p{L}/u.test(password) || !/\d/.test(password)) {
    return "Ajoutez au moins une lettre et un chiffre.";
  }
  return null;
}

export function validateFirstName(name: string): string | null {
  const value = name.trim().replace(/\s+/g, " ");
  if (!value) {
    return "Saisissez votre prénom.";
  }
  if (value.length > 40 || !/^[\p{L}\p{M}' ’-]+$/u.test(value) || !/\p{L}/u.test(value)) {
    return "Uniquement des lettres, espaces, tirets ou apostrophes (40 max).";
  }
  return null;
}

export function ageAt(birthdate: Date, now: Date = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const beforeBirthday =
    now.getMonth() < birthdate.getMonth() || (now.getMonth() === birthdate.getMonth() && now.getDate() < birthdate.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export type BirthdateParts = { day: string; month: string; year: string };

/** Returns an ISO date (YYYY-MM-DD) or an error message. */
export function parseBirthdate(parts: BirthdateParts, now: Date = new Date()): { iso?: string; error?: string } {
  const day = Number(parts.day);
  const month = Number(parts.month);
  const year = Number(parts.year);
  if (!Number.isInteger(day) || !Number.isInteger(month) || !Number.isInteger(year) || parts.year.length !== 4) {
    return { error: "Date incomplète (JJ / MM / AAAA)." };
  }
  const date = new Date(year, month - 1, day);
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageAt(date, now);
  if (age < MIN_AGE) {
    return { error: "Lueur est réservée aux personnes majeures (18 ans et plus)." };
  }
  if (age > 120) {
    return { error: "Date de naissance invalide." };
  }
  const pad = (n: number) => String(n).padStart(2, "0");
  return { iso: `${year}-${pad(month)}-${pad(day)}` };
}

export function splitBirthdate(iso: string): BirthdateParts {
  const [year = "", month = "", day = ""] = iso.split("-");
  return { day, month, year };
}
