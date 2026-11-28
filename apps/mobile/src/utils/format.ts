// Pure formatting helpers (no React Native imports: unit-tested with node --test).

export type GenderValue = "woman" | "man" | "nonbinary";

export const genderLabels: Record<GenderValue, string> = {
  woman: "Femme",
  man: "Homme",
  nonbinary: "Non-binaire"
};

export const interestedInLabels: Record<GenderValue, string> = {
  woman: "Des femmes",
  man: "Des hommes",
  nonbinary: "Des personnes non-binaires"
};

export function formatDistance(km: number | null | undefined): string | null {
  if (km === null || km === undefined) return null;
  if (km <= 1) return "À moins d'1 km";
  return `À ${km} km`;
}

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

function pad(n: number): string {
  return n < 10 ? `0${n}` : String(n);
}

/** "à l'instant", "il y a 5 min", "il y a 3 h", "hier", "12/03". */
export function formatRelative(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const diff = now.getTime() - date.getTime();
  if (Number.isNaN(diff)) return "";
  if (diff < MINUTE) return "à l'instant";
  if (diff < HOUR) return `il y a ${Math.floor(diff / MINUTE)} min`;
  if (diff < DAY && date.getDate() === now.getDate()) return `il y a ${Math.floor(diff / HOUR)} h`;
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (date.toDateString() === yesterday.toDateString()) return "hier";
  if (diff < 7 * DAY) return `il y a ${Math.max(1, Math.round(diff / DAY))} j`;
  return `${pad(date.getDate())}/${pad(date.getMonth() + 1)}`;
}

/** Time shown under a chat bubble: "14:05", or "hier 14:05", or "12/03 14:05". */
export function formatMessageTime(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const time = `${pad(date.getHours())}:${pad(date.getMinutes())}`;
  if (date.toDateString() === now.toDateString()) return time;
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (date.toDateString() === yesterday.toDateString()) return `hier ${time}`;
  return `${pad(date.getDate())}/${pad(date.getMonth() + 1)} ${time}`;
}

export function truncate(text: string, max: number): string {
  const chars = Array.from(text);
  return chars.length <= max ? text : `${chars.slice(0, max - 1).join("")}…`;
}
