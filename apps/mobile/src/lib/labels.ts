import type { Gender, RelationshipGoal, ReportReason } from "../api/types";

export const genderLabels: Record<Gender, string> = {
  woman: "Femme",
  man: "Homme",
  nonbinary: "Non-binaire"
};

export const interestedInLabels: Record<Gender, string> = {
  woman: "Des femmes",
  man: "Des hommes",
  nonbinary: "Des personnes non-binaires"
};

export const goalLabels: Record<RelationshipGoal, string> = {
  long_term: "Une relation durable",
  short_term: "Quelque chose de léger",
  friendship: "De nouvelles amitiés",
  unsure: "Je verrai bien"
};

export const goalShortLabels: Record<RelationshipGoal, string> = {
  long_term: "Relation durable",
  short_term: "Léger",
  friendship: "Amitié",
  unsure: "Ouvert·e"
};

export const reportReasonLabels: Record<ReportReason, string> = {
  fake_profile: "Faux profil ou arnaque",
  inappropriate_content: "Contenu inapproprié",
  harassment: "Harcèlement ou propos offensants",
  spam: "Spam ou publicité",
  underage: "Personne mineure",
  other: "Autre raison"
};

export const GENDERS: Gender[] = ["woman", "man", "nonbinary"];
export const GOALS: RelationshipGoal[] = ["long_term", "short_term", "friendship", "unsure"];
export const REPORT_REASONS: ReportReason[] = ["fake_profile", "inappropriate_content", "harassment", "spam", "underage", "other"];
