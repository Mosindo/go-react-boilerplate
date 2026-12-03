// Pure formatting helpers (no imports, so they can be unit tested with `node --test`).

export type Gender = "woman" | "man" | "nonbinary";

export const GENDER_OPTIONS: { value: Gender; label: string; plural: string }[] = [
  { value: "woman", label: "Femme", plural: "Des femmes" },
  { value: "man", label: "Homme", plural: "Des hommes" },
  { value: "nonbinary", label: "Non-binaire", plural: "Des personnes non-binaires" }
];

export function genderLabel(gender: string): string {
  return GENDER_OPTIONS.find((g) => g.value === gender)?.label ?? "";
}

export function distanceLabel(km: number | null | undefined): string | null {
  if (km === null || km === undefined) {
    return null;
  }
  if (km <= 2) {
    return "À moins de 2 km";
  }
  return `À environ ${km} km`;
}

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

function pad(n: number): string {
  return n < 10 ? `0${n}` : String(n);
}

/** "14:05" */
export function clockTime(date: Date): string {
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

/** Short relative label used in lists: "à l'instant", "5 min", "14:05", "hier", "12/03". */
export function shortRelative(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const diff = now.getTime() - date.getTime();
  if (diff < MINUTE) {
    return "à l'instant";
  }
  if (diff < HOUR) {
    return `${Math.floor(diff / MINUTE)} min`;
  }
  if (sameDay(date, now)) {
    return clockTime(date);
  }
  const yesterday = new Date(now.getTime() - DAY);
  if (sameDay(date, yesterday)) {
    return "hier";
  }
  return `${pad(date.getDate())}/${pad(date.getMonth() + 1)}`;
}

/** Day separator label in a conversation. */
export function dayLabel(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  if (sameDay(date, now)) {
    return "Aujourd'hui";
  }
  if (sameDay(date, new Date(now.getTime() - DAY))) {
    return "Hier";
  }
  return `${pad(date.getDate())}/${pad(date.getMonth() + 1)}/${date.getFullYear()}`;
}

export function initials(name: string): string {
  return name.trim().charAt(0).toUpperCase() || "?";
}
