// Client-side validation mirrors the API rules for instant feedback. The
// server remains the source of truth and re-validates everything.

export const MIN_AGE = 18;

export function isValidEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}

export function passwordProblem(value: string): string | null {
  if (value.length < 8) {
    return "8 caractères minimum.";
  }
  if (value.length > 72) {
    return "72 caractères maximum.";
  }
  if (!/[0-9]/.test(value) || !/[^0-9\s]/.test(value)) {
    return "Utilise au moins une lettre et un chiffre.";
  }
  return null;
}

export function ageFromBirthdate(birthdate: Date, now: Date = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const m = now.getMonth() - birthdate.getMonth();
  if (m < 0 || (m === 0 && now.getDate() < birthdate.getDate())) {
    age--;
  }
  return age;
}

/** Parses day/month/year inputs into an ISO date (YYYY-MM-DD) or returns an error message. */
export function parseBirthdate(day: string, month: string, year: string, now: Date = new Date()): { iso: string } | { error: string } {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { error: "Renseigne une date complète (JJ / MM / AAAA)." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageFromBirthdate(date, now);
  if (age < MIN_AGE) {
    return { error: "Lueur est réservée aux personnes majeures (18 ans et plus)." };
  }
  if (age > 99) {
    return { error: "Vérifie ton année de naissance." };
  }
  const pad = (n: number) => String(n).padStart(2, "0");
  return { iso: `${y}-${pad(m)}-${pad(d)}` };
}

export function firstNameProblem(value: string): string | null {
  const trimmed = value.trim();
  if (trimmed.length < 1) {
    return "Ton prénom est requis.";
  }
  if (trimmed.length > 40) {
    return "40 caractères maximum.";
  }
  if (!/^[\p{L}\p{M}' ’-]+$/u.test(trimmed)) {
    return "Lettres, espaces, tirets et apostrophes uniquement.";
  }
  return null;
}
