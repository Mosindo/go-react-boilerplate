import type { Gender, RelationshipGoal, ReportReason } from "../api/types";

export const genderOptions: { value: Gender; label: string; plural: string }[] = [
  { value: "woman", label: "Femme", plural: "Femmes" },
  { value: "man", label: "Homme", plural: "Hommes" },
  { value: "nonbinary", label: "Non-binaire", plural: "Personnes non-binaires" }
];

export const goalOptions: { value: RelationshipGoal; label: string; emoji: string }[] = [
  { value: "long_term", label: "Une relation sérieuse", emoji: "💞" },
  { value: "short_term", label: "Quelque chose de léger", emoji: "✨" },
  { value: "friendship", label: "De nouvelles amitiés", emoji: "🤝" },
  { value: "unsure", label: "Je verrai bien", emoji: "🌱" }
];

export const reportReasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil ou arnaque" },
  { value: "inappropriate_content", label: "Photos ou contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "spam", label: "Spam ou publicité" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre raison" }
];

export function genderLabel(value: Gender): string {
  return genderOptions.find((g) => g.value === value)?.label ?? value;
}

export function goalLabel(value: RelationshipGoal): string {
  return goalOptions.find((g) => g.value === value)?.label ?? value;
}
