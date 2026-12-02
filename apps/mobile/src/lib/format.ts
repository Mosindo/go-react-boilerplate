// Pure formatting helpers (French copy) shared by screens and unit tests.

export type GenderValue = "woman" | "man" | "nonbinary";

export const GENDER_OPTIONS: { value: GenderValue; label: string; plural: string }[] = [
  { value: "woman", label: "Femme", plural: "Des femmes" },
  { value: "man", label: "Homme", plural: "Des hommes" },
  { value: "nonbinary", label: "Non-binaire", plural: "Des personnes non-binaires" }
];

export function genderLabel(value: GenderValue): string {
  return GENDER_OPTIONS.find((g) => g.value === value)?.label ?? value;
}

export function formatDistance(km: number | null | undefined): string | null {
  if (km === null || km === undefined) return null;
  // The API already returns coarse values (5 km steps, then 10 km).
  return km <= 5 ? "À moins de 5 km" : `À environ ${km} km`;
}

function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

const pad = (n: number) => String(n).padStart(2, "0");

export function clockTime(iso: string): string {
  const d = new Date(iso);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** Short relative label for lists: "à l'instant", "12 min", "14:05", "hier", "12/03". */
export function relativeTime(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const diffMs = now.getTime() - date.getTime();
  const minutes = Math.floor(diffMs / 60_000);
  if (minutes < 1) return "à l'instant";
  if (minutes < 60) return `${minutes} min`;
  if (sameDay(date, now)) return clockTime(iso);
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, yesterday)) return "hier";
  return `${pad(date.getDate())}/${pad(date.getMonth() + 1)}`;
}

const MONTHS = ["janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"];

/** Separator label for chat threads: "Aujourd'hui", "Hier", "3 mars 2026". */
export function dayLabel(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  if (sameDay(date, now)) return "Aujourd'hui";
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, yesterday)) return "Hier";
  return `${date.getDate()} ${MONTHS[date.getMonth()]} ${date.getFullYear()}`;
}

export function isSameDay(a: string, b: string): boolean {
  return sameDay(new Date(a), new Date(b));
}

export const REPORT_REASONS = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "scam", label: "Arnaque ou demande d'argent" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
] as const;
