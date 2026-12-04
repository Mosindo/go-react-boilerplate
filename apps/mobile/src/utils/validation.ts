export const MIN_AGE = 18;

export function normalizeEmail(email: string): string {
  return email.trim().toLowerCase();
}

export function isValidEmail(email: string): boolean {
  return /^[^\s@,<>]+@[^\s@,<>]+\.[^\s@,<>]+$/.test(normalizeEmail(email));
}

/** Mirrors the server policy: 8-128 chars with at least one letter and one digit. */
export function passwordProblem(password: string): string | null {
  if (password.length < 8) return "8 caractères minimum.";
  if (password.length > 128) return "128 caractères maximum.";
  if (!/\p{L}/u.test(password)) return "Ajoutez au moins une lettre.";
  if (!/\p{N}/u.test(password)) return "Ajoutez au moins un chiffre.";
  return null;
}

export function firstNameProblem(name: string): string | null {
  const trimmed = name.trim().replace(/\s+/g, " ");
  if (!trimmed) return "Indiquez votre prénom.";
  if ([...trimmed].length > 40) return "40 caractères maximum.";
  if (!/^[\p{L} '’-]+$/u.test(trimmed)) return "Lettres, espaces, tirets et apostrophes uniquement.";
  return null;
}

export function ageOn(birth: Date, today: Date): number {
  let age = today.getFullYear() - birth.getFullYear();
  const m = today.getMonth() - birth.getMonth();
  if (m < 0 || (m === 0 && today.getDate() < birth.getDate())) {
    age -= 1;
  }
  return age;
}

export type BirthdateResult = { iso: string; age: number } | { error: string };

/** Parses day/month/year inputs into an ISO date and checks the 18+ rule. */
export function parseBirthdate(day: string, month: string, year: string, today: Date = new Date()): BirthdateResult {
  const d = Number(day);
  const m = Number(month);
  const y = Number(year);
  if (!Number.isInteger(d) || !Number.isInteger(m) || !Number.isInteger(y) || year.length !== 4) {
    return { error: "Date incomplète." };
  }
  const date = new Date(y, m - 1, d);
  if (date.getFullYear() !== y || date.getMonth() !== m - 1 || date.getDate() !== d) {
    return { error: "Cette date n'existe pas." };
  }
  const age = ageOn(date, today);
  if (age < MIN_AGE) {
    return { error: "Lueur est réservé aux personnes majeures." };
  }
  if (age > 100) {
    return { error: "Date de naissance invalide." };
  }
  const iso = `${y}-${String(m).padStart(2, "0")}-${String(d).padStart(2, "0")}`;
  return { iso, age };
}

/** Random id used to reconcile optimistic chat messages. */
export function clientId(): string {
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
}
