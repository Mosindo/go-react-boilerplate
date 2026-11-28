// Client-side validation mirrors the API rules for instant feedback. The
// server remains the authority and re-validates everything.

export const MIN_AGE = 18;
export const MAX_AGE = 99;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function isValidEmail(email: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@.]+$/.test(normalizeEmail(email));
}

export function passwordProblem(password: string): string | null {
  if (password.length < 8) return "8 caractères minimum.";
  if (password.length > 128) return "128 caractères maximum.";
  if (!/[0-9]/.test(password) || !/[^0-9\s]/.test(password)) return "Au moins une lettre et un chiffre.";
  return null;
}

export function isValidFirstName(name: string): boolean {
  const trimmed = name.trim();
  return trimmed.length > 0 && Array.from(trimmed).length <= 40 && /^[\p{L}\p{M}' ’-]+$/u.test(trimmed);
}

export function ageOn(birth: Date, now: Date): number {
  let age = now.getFullYear() - birth.getFullYear();
  const m = now.getMonth() - birth.getMonth();
  if (m < 0 || (m === 0 && now.getDate() < birth.getDate())) age -= 1;
  return age;
}

export type BirthdateResult = { ok: true; iso: string; age: number } | { ok: false; error: string };

/** Parses a French formatted date (JJ/MM/AAAA) and enforces the 18+ rule. */
export function parseBirthdate(input: string, now: Date = new Date()): BirthdateResult {
  const match = /^(\d{1,2})[/.\- ](\d{1,2})[/.\- ](\d{4})$/.exec(input.trim());
  if (!match) return { ok: false, error: "Format attendu : JJ/MM/AAAA." };
  const day = Number(match[1]);
  const month = Number(match[2]);
  const year = Number(match[3]);
  const date = new Date(year, month - 1, day);
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) {
    return { ok: false, error: "Cette date n'existe pas." };
  }
  const age = ageOn(date, now);
  if (age < MIN_AGE) return { ok: false, error: "Braise est réservé aux personnes majeures (18 ans et plus)." };
  if (age > MAX_AGE) return { ok: false, error: "Vérifiez l'année de naissance." };
  const iso = `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
  return { ok: true, iso, age };
}

/** Converts an ISO date (AAAA-MM-JJ) back to the French input format. */
export function isoToFrench(iso: string | null | undefined): string {
  if (!iso) return "";
  const [y, m, d] = iso.split("-");
  return y && m && d ? `${d}/${m}/${y}` : "";
}

/** Inserts slashes while the user types digits: 0503199 -> 05/03/199. */
export function maskBirthdate(raw: string): string {
  const digits = raw.replace(/\D/g, "").slice(0, 8);
  if (digits.length <= 2) return digits;
  if (digits.length <= 4) return `${digits.slice(0, 2)}/${digits.slice(2)}`;
  return `${digits.slice(0, 2)}/${digits.slice(2, 4)}/${digits.slice(4)}`;
}
