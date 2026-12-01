/** Human-friendly approximate distance. The server already blurs it. */
export function formatDistance(km: number | undefined): string | null {
  if (km === undefined || km === null || Number.isNaN(km)) {
    return null;
  }
  if (km <= 1) {
    return "À moins de 2 km";
  }
  return `À environ ${km} km`;
}

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** Short relative time for lists ("à l'instant", "5 min", "3 h", "hier", "12/04"). */
export function formatRelative(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const diff = now.getTime() - date.getTime();
  if (Number.isNaN(diff)) {
    return "";
  }
  if (diff < MINUTE) {
    return "à l'instant";
  }
  if (diff < HOUR) {
    return `${Math.floor(diff / MINUTE)} min`;
  }
  if (diff < DAY && now.getDate() === date.getDate()) {
    return `${Math.floor(diff / HOUR)} h`;
  }
  if (diff < 2 * DAY) {
    return "hier";
  }
  if (diff < 7 * DAY) {
    return date.toLocaleDateString("fr-FR", { weekday: "short" });
  }
  return `${String(date.getDate()).padStart(2, "0")}/${String(date.getMonth() + 1).padStart(2, "0")}`;
}

/** Message timestamp: "14:05". */
export function formatClock(iso: string): string {
  const date = new Date(iso);
  return `${String(date.getHours()).padStart(2, "0")}:${String(date.getMinutes()).padStart(2, "0")}`;
}

/** Day separator in a conversation. */
export function formatDay(iso: string, now: Date = new Date()): string {
  const date = new Date(iso);
  const startOf = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const days = Math.round((startOf(now) - startOf(date)) / DAY);
  if (days === 0) {
    return "Aujourd'hui";
  }
  if (days === 1) {
    return "Hier";
  }
  return date.toLocaleDateString("fr-FR", {
    day: "numeric",
    month: "long",
    year: date.getFullYear() === now.getFullYear() ? undefined : "numeric"
  });
}

export function isSameDay(a: string, b: string): boolean {
  const da = new Date(a);
  const db = new Date(b);
  return da.getFullYear() === db.getFullYear() && da.getMonth() === db.getMonth() && da.getDate() === db.getDate();
}
