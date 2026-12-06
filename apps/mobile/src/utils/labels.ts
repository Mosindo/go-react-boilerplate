import type { Gender, LookingFor, ReportReason } from "../api/types";

export const genderOptions: { value: Gender; label: string; plural: string }[] = [
  { value: "woman", label: "Femme", plural: "Des femmes" },
  { value: "man", label: "Homme", plural: "Des hommes" },
  { value: "nonbinary", label: "Non-binaire", plural: "Des personnes non-binaires" }
];

export const lookingForOptions: { value: LookingFor; label: string; emoji: string }[] = [
  { value: "serious", label: "Une relation sérieuse", emoji: "💛" },
  { value: "casual", label: "Quelque chose de léger", emoji: "✨" },
  { value: "friends", label: "De nouvelles amitiés", emoji: "🤝" },
  { value: "unsure", label: "Je verrai bien", emoji: "🌙" }
];

export const reportReasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil ou arnaque" },
  { value: "inappropriate_content", label: "Photos ou contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "spam", label: "Spam ou publicité" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre chose" }
];

export function genderLabel(gender: Gender): string {
  return genderOptions.find((g) => g.value === gender)?.label ?? gender;
}

export function lookingForLabel(value: LookingFor): string {
  const option = lookingForOptions.find((o) => o.value === value);
  return option ? `${option.emoji} ${option.label}` : value;
}
