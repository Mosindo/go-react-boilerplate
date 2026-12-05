const GENDER_LABELS: Record<string, string> = {
  woman: "Femme",
  man: "Homme",
  nonbinary: "Non-binaire"
};

export const GENDERS = ["woman", "man", "nonbinary"] as const;
export type Gender = (typeof GENDERS)[number];

export function genderLabel(gender: string): string {
  return GENDER_LABELS[gender] ?? gender;
}

/** Plural-aware label for the "interested in" preference. */
export function seekingLabel(gender: Gender): string {
  return { woman: "Des femmes", man: "Des hommes", nonbinary: "Des personnes non-binaires" }[gender];
}

export function formatDistance(km: number | null | undefined): string | null {
  if (km === null || km === undefined) {
    return null;
  }
  return km <= 1 ? "À moins de 2 km" : `À ${km} km`;
}

function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

/** Time of a chat message: "14:05", "Hier 14:05" or "12 mars 14:05". */
export function formatMessageTime(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const time = `${String(date.getHours()).padStart(2, "0")}:${String(date.getMinutes()).padStart(2, "0")}`;
  if (sameDay(date, now)) {
    return time;
  }
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, yesterday)) {
    return `Hier ${time}`;
  }
  return `${date.getDate()} ${MONTHS[date.getMonth()]} ${time}`;
}

const MONTHS = ["janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."];

/** Relative label used in lists: "à l'instant", "5 min", "3 h", "hier", "12 mars". */
export function formatRelative(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const diff = Math.max(0, now.getTime() - date.getTime());
  const minutes = Math.floor(diff / 60_000);
  if (minutes < 1) {
    return "à l'instant";
  }
  if (minutes < 60) {
    return `${minutes} min`;
  }
  const hours = Math.floor(minutes / 60);
  if (hours < 24 && sameDay(date, now)) {
    return `${hours} h`;
  }
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, yesterday)) {
    return "hier";
  }
  return `${date.getDate()} ${MONTHS[date.getMonth()]}`;
}
