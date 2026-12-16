export const MIN_AGE = 18;

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim());
}

/** Mirrors the server policy: 8-72 bytes, at least one letter and one digit. */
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

export function ageFromBirthdate(birthdate: Date, now: Date = new Date()): number {
  let age = now.getFullYear() - birthdate.getFullYear();
  const beforeBirthday =
    now.getMonth() < birthdate.getMonth() || (now.getMonth() === birthdate.getMonth() && now.getDate() < birthdate.getDate());
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export type BirthdateCheck = { ok: true; iso: string; age: number } | { ok: false; error: string };

/** Validates a day/month/year triple typed by the user. */
export function checkBirthdate(day: string, month: string, year: string, now: Date = new Date()): BirthdateCheck {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { ok: false, error: "Saisissez une date complète (JJ / MM / AAAA)." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { ok: false, error: "Cette date n'existe pas." };
  }
  const age = ageFromBirthdate(date, now);
  if (age < MIN_AGE) {
    return { ok: false, error: "Meetsme est réservé aux personnes majeures." };
  }
  if (age > 110) {
    return { ok: false, error: "Vérifiez l'année de naissance." };
  }
  const iso = `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
  return { ok: true, iso, age };
}

export function isValidFirstName(name: string): boolean {
  const trimmed = name.trim();
  return trimmed.length > 0 && trimmed.length <= 40 && /^[\p{L}\p{M}' ’-]+$/u.test(trimmed) && /\p{L}/u.test(trimmed);
}
