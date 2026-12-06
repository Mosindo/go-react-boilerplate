const DAY = 24 * 60 * 60 * 1000;

export function formatDistance(km: number | null | undefined): string | null {
  if (km === null || km === undefined) {
    return null;
  }
  if (km <= 1) {
    return "À moins de 1 km";
  }
  return `À ${km} km`;
}

/** Short time for message bubbles: "14:05". */
export function formatClock(iso: string): string {
  const d = new Date(iso);
  return `${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
}

/** Relative label for lists: "À l'instant", "5 min", "14:05", "Hier", "12/03". */
export function formatRelative(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const diff = now.getTime() - date.getTime();
  if (diff < 60_000) {
    return "À l'instant";
  }
  if (diff < 60 * 60_000) {
    return `${Math.floor(diff / 60_000)} min`;
  }
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  if (date.getTime() >= startOfToday) {
    return formatClock(iso);
  }
  if (date.getTime() >= startOfToday - DAY) {
    return "Hier";
  }
  return `${String(date.getDate()).padStart(2, "0")}/${String(date.getMonth() + 1).padStart(2, "0")}`;
}

/** Day separator label in a conversation. */
export function formatDay(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  if (date.getTime() >= startOfToday) {
    return "Aujourd'hui";
  }
  if (date.getTime() >= startOfToday - DAY) {
    return "Hier";
  }
  const months = ["janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."];
  return `${date.getDate()} ${months[date.getMonth()]} ${date.getFullYear()}`;
}

export function sameDay(a: string, b: string): boolean {
  const x = new Date(a);
  const y = new Date(b);
  return x.getFullYear() === y.getFullYear() && x.getMonth() === y.getMonth() && x.getDate() === y.getDate();
}
