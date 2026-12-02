// Pure validation helpers (no React Native imports) shared by forms and unit tests.
// The API re-validates everything: these only give instant, friendly feedback.

export const MIN_AGE = 18;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalizeEmail(email));
}

export function passwordProblem(password: string): string | null {
  if (password.length < 8) return "Au moins 8 caractères.";
  if (new TextEncoder().encode(password).length > 72) return "72 caractères maximum.";
  if (!/\p{L}/u.test(password) || !/\p{N}/u.test(password)) return "Au moins une lettre et un chiffre.";
  return null;
}

export function firstNameProblem(name: string): string | null {
  const clean = name.trim().replace(/\s+/g, " ");
  if (clean.length === 0) return "Indiquez votre prénom.";
  if ([...clean].length > 40) return "40 caractères maximum.";
  if (!/^[\p{L}\p{M}' ’-]+$/u.test(clean)) return "Lettres, espaces, tirets et apostrophes uniquement.";
  return null;
}

/** Inserts slashes while the user types a DD/MM/YYYY date. */
export function maskDateInput(raw: string): string {
  const digits = raw.replace(/\D/g, "").slice(0, 8);
  if (digits.length <= 2) return digits;
  if (digits.length <= 4) return `${digits.slice(0, 2)}/${digits.slice(2)}`;
  return `${digits.slice(0, 2)}/${digits.slice(2, 4)}/${digits.slice(4)}`;
}

/** Parses a DD/MM/YYYY string into an ISO date (YYYY-MM-DD), or null if impossible. */
export function parseFrenchDate(value: string): string | null {
  const match = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(value.trim());
  if (!match) return null;
  const [, dd, mm, yyyy] = match;
  const day = Number(dd);
  const month = Number(mm);
  const year = Number(yyyy);
  const date = new Date(Date.UTC(year, month - 1, day));
  if (date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) return null;
  return `${yyyy}-${mm}-${dd}`;
}

export function isoToFrenchDate(iso: string): string {
  const [y, m, d] = iso.split("-");
  return y && m && d ? `${d}/${m}/${y}` : "";
}

/** Age in completed years on `today` for an ISO birthdate. */
export function ageOn(isoBirthdate: string, today: Date = new Date()): number {
  const [y, m, d] = isoBirthdate.split("-").map(Number);
  let age = today.getFullYear() - y;
  const beforeBirthday = today.getMonth() + 1 < m || (today.getMonth() + 1 === m && today.getDate() < d);
  if (beforeBirthday) age -= 1;
  return age;
}

export function birthdateProblem(value: string, today: Date = new Date()): string | null {
  const iso = parseFrenchDate(value);
  if (!iso) return "Format attendu : JJ/MM/AAAA.";
  const age = ageOn(iso, today);
  if (age < MIN_AGE) return "Lueur est réservé aux personnes majeures.";
  if (age > 120) return "Date de naissance invalide.";
  return null;
}
