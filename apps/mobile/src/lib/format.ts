// Pure formatting helpers (no React Native imports) so they stay unit-testable.

export function formatDistance(km: number | null | undefined): string | null {
  if (km === null || km === undefined) {
    return null;
  }
  if (km <= 1) {
    return "À moins de 2 km";
  }
  return `À ${km} km`;
}

const pad = (n: number) => String(n).padStart(2, "0");

export function formatClock(iso: string): string {
  const d = new Date(iso);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** Compact relative time used in lists: "à l'instant", "5 min", "14:02", "hier", "12/03". */
export function formatRelative(iso: string, now: Date = new Date()): string {
  const d = new Date(iso);
  const diffMs = now.getTime() - d.getTime();
  const minutes = Math.floor(diffMs / 60000);
  if (minutes < 1) {
    return "à l'instant";
  }
  if (minutes < 60) {
    return `${minutes} min`;
  }
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  if (d.getTime() >= startOfToday) {
    return formatClock(iso);
  }
  if (d.getTime() >= startOfToday - 86400000) {
    return "hier";
  }
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}`;
}

/** Day separator label inside a conversation. */
export function formatDay(iso: string, now: Date = new Date()): string {
  const d = new Date(iso);
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  if (d.getTime() >= startOfToday) {
    return "Aujourd'hui";
  }
  if (d.getTime() >= startOfToday - 86400000) {
    return "Hier";
  }
  const months = ["janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "déc."];
  const sameYear = d.getFullYear() === now.getFullYear();
  return `${d.getDate()} ${months[d.getMonth()]}${sameYear ? "" : ` ${d.getFullYear()}`}`;
}

export function isSameDay(a: string, b: string): boolean {
  const x = new Date(a);
  const y = new Date(b);
  return x.getFullYear() === y.getFullYear() && x.getMonth() === y.getMonth() && x.getDate() === y.getDate();
}
