import type { ProfileInput } from "../../api/types";

export const MIN_AGE = 18;
export const MAX_INTERESTS = 10;

export function ageFromBirthdate(birthdate: string, now = new Date()): number | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(birthdate);
  if (!match) {
    return null;
  }
  const [year, month, day] = [Number(match[1]), Number(match[2]), Number(match[3])];
  const date = new Date(Date.UTC(year, month - 1, day));
  if (date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) {
    return null;
  }
  let age = now.getUTCFullYear() - year;
  const beforeBirthday =
    now.getUTCMonth() + 1 < month || (now.getUTCMonth() + 1 === month && now.getUTCDate() < day);
  if (beforeBirthday) {
    age -= 1;
  }
  return age;
}

export function toIsoDate(day: string, month: string, year: string): string {
  return `${year.padStart(4, "0")}-${month.padStart(2, "0")}-${day.padStart(2, "0")}`;
}

/** Client-side checks for fast feedback. The API re-validates everything. */
export function validateProfile(input: ProfileInput): string | null {
  const name = input.firstName.trim();
  if (!name) {
    return "Indiquez votre prénom.";
  }
  if (!/^[\p{L}][\p{L} '’-]*$/u.test(name) || name.length > 40) {
    return "Le prénom ne doit contenir que des lettres.";
  }
  const age = ageFromBirthdate(input.birthdate);
  if (age === null || age > 99) {
    return "Date de naissance invalide.";
  }
  if (age < MIN_AGE) {
    return "Lueur est réservée aux personnes majeures (18 ans et plus).";
  }
  if (input.bio.length > 500) {
    return "La bio est limitée à 500 caractères.";
  }
  if (input.heightCm !== null && (input.heightCm < 120 || input.heightCm > 230)) {
    return "La taille doit être comprise entre 120 et 230 cm.";
  }
  if (input.interestIds.length > MAX_INTERESTS) {
    return "Choisissez jusqu'à 10 centres d'intérêt.";
  }
  return null;
}
