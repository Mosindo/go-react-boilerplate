// Client-side validation mirrors the server rules for fast feedback.
// The API remains the source of truth and re-validates everything.

export const MIN_AGE = 18;
export const MAX_AGE = 100;
export const MAX_BIO_LENGTH = 500;
export const MAX_CITY_LENGTH = 80;
export const MAX_FIRST_NAME_LENGTH = 40;
export const MAX_INTERESTS = 10;
export const MAX_PHOTOS = 6;
export const MAX_MESSAGE_LENGTH = 2000;
export const MIN_PASSWORD_LENGTH = 8;

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function validateEmail(email: string): string | null {
  const normalized = normalizeEmail(email);
  if (!normalized) {
    return "Enter your email.";
  }
  if (normalized.length > 254 || !EMAIL_PATTERN.test(normalized)) {
    return "That email doesn't look right.";
  }
  return null;
}

export function validatePassword(password: string): string | null {
  if (password.length < MIN_PASSWORD_LENGTH) {
    return `Use at least ${MIN_PASSWORD_LENGTH} characters.`;
  }
  if (password.length > 128) {
    return "Use 128 characters or fewer.";
  }
  return null;
}

export function validateFirstName(name: string): string | null {
  const trimmed = name.trim();
  if (!trimmed) {
    return "Tell us your first name.";
  }
  if (trimmed.length > MAX_FIRST_NAME_LENGTH) {
    return `Keep it under ${MAX_FIRST_NAME_LENGTH} characters.`;
  }
  if (!/^[\p{L}\p{M} '’-]+$/u.test(trimmed)) {
    return "Use letters only (spaces, hyphens and apostrophes are fine).";
  }
  return null;
}

/** Parses a strict YYYY-MM-DD date. Returns null when invalid. */
export function parseBirthdate(value: string): Date | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value.trim());
  if (!match) {
    return null;
  }
  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const date = new Date(Date.UTC(year, month - 1, day));
  if (date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) {
    return null;
  }
  return date;
}

export function ageOn(birthdate: Date, today: Date = new Date()): number {
  let age = today.getUTCFullYear() - birthdate.getUTCFullYear();
  const monthDiff = today.getUTCMonth() - birthdate.getUTCMonth();
  if (monthDiff < 0 || (monthDiff === 0 && today.getUTCDate() < birthdate.getUTCDate())) {
    age -= 1;
  }
  return age;
}

export function validateBirthdate(value: string, today: Date = new Date()): string | null {
  const date = parseBirthdate(value);
  if (!date) {
    return "Use the format YYYY-MM-DD.";
  }
  const age = ageOn(date, today);
  if (age < MIN_AGE) {
    return `You need to be at least ${MIN_AGE} to use Lueur.`;
  }
  if (age > MAX_AGE) {
    return "Please check your birthdate.";
  }
  return null;
}

export function validateAgeRange(minAge: number, maxAge: number): string | null {
  if (!Number.isInteger(minAge) || !Number.isInteger(maxAge)) {
    return "Ages must be whole numbers.";
  }
  if (minAge < MIN_AGE || maxAge > MAX_AGE || minAge > maxAge) {
    return `Pick an age range between ${MIN_AGE} and ${MAX_AGE}.`;
  }
  return null;
}

export function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value));
}
