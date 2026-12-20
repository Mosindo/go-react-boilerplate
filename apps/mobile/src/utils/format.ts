import type { Gender, RelationshipGoal, ReportReason } from "../api/types";

export const GENDER_OPTIONS: { value: Gender; label: string; plural: string }[] = [
  { value: "woman", label: "Femme", plural: "Des femmes" },
  { value: "man", label: "Homme", plural: "Des hommes" },
  { value: "nonbinary", label: "Non-binaire", plural: "Des personnes non-binaires" }
];

export const GOAL_OPTIONS: { value: RelationshipGoal; label: string }[] = [
  { value: "long_term", label: "Une relation durable" },
  { value: "short_term", label: "Quelque chose de léger" },
  { value: "friendship", label: "De nouvelles amitiés" },
  { value: "undecided", label: "Je verrai bien" }
];

export const REPORT_REASONS: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement" },
  { value: "spam", label: "Spam ou arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

export function genderLabel(gender: Gender): string {
  return GENDER_OPTIONS.find((option) => option.value === gender)?.label ?? gender;
}

export function goalLabel(goal: RelationshipGoal | null): string | null {
  if (!goal) return null;
  return GOAL_OPTIONS.find((option) => option.value === goal)?.label ?? null;
}

export function distanceLabel(distanceKm: number | null): string | null {
  if (distanceKm === null) return null;
  if (distanceKm <= 1) return "à moins de 1 km";
  return `à ${distanceKm} km`;
}

const timeFormatter = new Intl.DateTimeFormat("fr-FR", { hour: "2-digit", minute: "2-digit" });
const dayFormatter = new Intl.DateTimeFormat("fr-FR", { day: "numeric", month: "short" });
const weekdayFormatter = new Intl.DateTimeFormat("fr-FR", { weekday: "short" });

function startOfDay(date: Date): number {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
}

/** Compact timestamp for lists: "14:05", "hier", "lun.", "3 févr." */
export function shortTimestamp(iso: string, now = new Date()): string {
  const date = new Date(iso);
  const dayDelta = Math.round((startOfDay(now) - startOfDay(date)) / 86_400_000);
  if (dayDelta <= 0) return timeFormatter.format(date);
  if (dayDelta === 1) return "hier";
  if (dayDelta < 7) return weekdayFormatter.format(date);
  return dayFormatter.format(date);
}

export function messageTime(iso: string): string {
  return timeFormatter.format(new Date(iso));
}

export function dayHeading(iso: string, now = new Date()): string {
  const date = new Date(iso);
  const dayDelta = Math.round((startOfDay(now) - startOfDay(date)) / 86_400_000);
  if (dayDelta <= 0) return "Aujourd'hui";
  if (dayDelta === 1) return "Hier";
  return new Intl.DateTimeFormat("fr-FR", { weekday: "long", day: "numeric", month: "long" }).format(date);
}
