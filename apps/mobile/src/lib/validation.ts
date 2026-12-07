/** Client-side checks mirror the API rules for instant feedback; the server stays authoritative. */

export const MIN_AGE = 18;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function validateEmail(email: string): string | null {
  const v = normalizeEmail(email);
  if (!v) return "Saisissez votre e-mail.";
  if (!/^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/.test(v)) return "Adresse e-mail invalide.";
  return null;
}

export function validatePassword(password: string): string | null {
  if (password.length < 8) return "8 caractères minimum.";
  if (utf8Length(password) > 72) return "72 caractères maximum.";
  if (!/\p{L}/u.test(password) || !/\p{N}/u.test(password)) return "Au moins une lettre et un chiffre.";
  return null;
}

export function utf8Length(value: string): number {
  let bytes = 0;
  for (const ch of value) {
    const code = ch.codePointAt(0) ?? 0;
    bytes += code < 0x80 ? 1 : code < 0x800 ? 2 : code < 0x10000 ? 3 : 4;
  }
  return bytes;
}

export function validateFirstName(name: string): string | null {
  const v = name.trim().replace(/\s+/g, " ");
  if (!v) return "Saisissez votre prénom.";
  if ([...v].length > 40) return "40 caractères maximum.";
  if (!/^[\p{L}\p{M}' .’-]+$/u.test(v) || !/\p{L}/u.test(v)) return "Lettres uniquement.";
  return null;
}

/** Parses "JJ/MM/AAAA" into ISO "AAAA-MM-JJ", or null when invalid. */
export function parseFrenchDate(input: string): string | null {
  const m = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(input.trim());
  if (!m) return null;
  const [, dd, mm, yyyy] = m;
  const d = new Date(Date.UTC(Number(yyyy), Number(mm) - 1, Number(dd)));
  if (d.getUTCFullYear() !== Number(yyyy) || d.getUTCMonth() !== Number(mm) - 1 || d.getUTCDate() !== Number(dd)) {
    return null;
  }
  return `${yyyy}-${mm}-${dd}`;
}

export function ageFromIso(iso: string, now = new Date()): number {
  const [y, m, d] = iso.split("-").map(Number);
  let age = now.getFullYear() - y;
  if (now.getMonth() + 1 < m || (now.getMonth() + 1 === m && now.getDate() < d)) age -= 1;
  return age;
}

export function validateBirthdate(input: string, now = new Date()): string | null {
  const iso = parseFrenchDate(input);
  if (!iso) return "Format attendu : JJ/MM/AAAA.";
  const age = ageFromIso(iso, now);
  if (age < MIN_AGE) return "Vous devez avoir au moins 18 ans.";
  if (age > 120) return "Date de naissance invalide.";
  return null;
}

/** Inserts slashes while typing a date: "1203" -> "12/03". */
export function maskDate(raw: string): string {
  const digits = raw.replace(/\D/g, "").slice(0, 8);
  if (digits.length <= 2) return digits;
  if (digits.length <= 4) return `${digits.slice(0, 2)}/${digits.slice(2)}`;
  return `${digits.slice(0, 2)}/${digits.slice(2, 4)}/${digits.slice(4)}`;
}

export function isoToFrench(iso: string): string {
  const [y, m, d] = iso.split("-");
  return y && m && d ? `${d}/${m}/${y}` : "";
}
